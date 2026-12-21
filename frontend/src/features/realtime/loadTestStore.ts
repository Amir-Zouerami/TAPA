import { errorMessage } from '@/shared/lib/errors';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { subscribeLoadTestProgress } from '@/shared/lib/loadTestEvents';
import type { LoadTestConfig, LoadTestReport } from '@/shared/types/domain';

import { createPanelStore } from './panelStore';

export type LoadTestMode = 'duration' | 'iterations';

export interface LoadTestHistoryEntry {
  id: string;
  label: string;
  recordedAt: string;
  report: LoadTestReport;
}

const MAX_HISTORY_ENTRIES = 5;

/** Load test form plus run state kept at module level. */
export interface LoadTestDraft {
  selectedReqId: string;
  virtualUsers: number;
  mode: LoadTestMode;
  durationSec: number;
  iterations: number;
  rampUpSec: number;
  warmupSec: number;
  thinkTimeMs: number;
  thinkTimeJitterMs: number;
  maxRps: number;
  thresholdErrorRate: string;
  thresholdP95: string;
  thresholdP99: string;
  thresholdMinRps: string;
  showAdvanced: boolean;
  runningExecId: string | null;
  liveReport: LoadTestReport | null;
  report: LoadTestReport | null;
  history: LoadTestHistoryEntry[];
  baselineId: string | null;
}

/**
 * Load test form plus live/completed run state at module level: a running test belongs to the
 * backend, so leaving the sub-tab must neither cancel it nor lose live updates or reports.
 */
export const useLoadTestStore = createPanelStore<LoadTestDraft>({
  selectedReqId: '',
  virtualUsers: 10,
  mode: 'duration',
  durationSec: 5,
  iterations: 100,
  rampUpSec: 0,
  warmupSec: 0,
  thinkTimeMs: 0,
  thinkTimeJitterMs: 0,
  maxRps: 0,
  thresholdErrorRate: '',
  thresholdP95: '',
  thresholdP99: '',
  thresholdMinRps: '',
  showAdvanced: false,
  runningExecId: null,
  liveReport: null,
  report: null,
  history: [],
  baselineId: null,
});

interface RunDeps {
  transport: WorkspaceTransport;
  config: LoadTestConfig;
  label: string;
  notify: (message: string, kind: 'success' | 'error') => void;
}

/**
 * Starts a run, streams live snapshots into the store, and records the final outcome even if
 * the panel has been unmounted meanwhile.
 */
export async function startLoadTest({
  transport,
  config,
  label,
  notify,
}: RunDeps) {
  const { patch } = useLoadTestStore.getState();
  const execId = `load-${crypto.randomUUID()}`;

  patch({ runningExecId: execId, liveReport: null });

  const unsubscribe = subscribeLoadTestProgress((ev) => {
    if (ev.executionId !== execId) return;
    useLoadTestStore.getState().patch({ liveReport: ev.report });
  });

  try {
    const report = await transport.runLoadTest(config, execId);
    const prev = useLoadTestStore.getState().draft;
    const entry: LoadTestHistoryEntry = {
      id: execId,
      label,
      recordedAt: new Date().toLocaleTimeString(),
      report,
    };
    const nextHistory = [entry, ...prev.history].slice(0, MAX_HISTORY_ENTRIES);

    patch({
      report,
      liveReport: report,
      history: nextHistory,
      baselineId:
        prev.baselineId && nextHistory.some((h) => h.id === prev.baselineId)
          ? prev.baselineId
          : null,
    });
    notify(
      `Load test finished: ${report.rps.toFixed(1)} req/s (${String(report.totalRequests)} total)`,
      'success',
    );
  } catch (err) {
    notify(errorMessage(err, 'Load test failed'), 'error');
  } finally {
    unsubscribe();
    patch({ runningExecId: null });
  }
}

/** Asks the backend to stop the active run; failures are reported, not thrown. */
export async function stopLoadTest(
  transport: WorkspaceTransport,
  notify: RunDeps['notify'],
) {
  const { runningExecId } = useLoadTestStore.getState().draft;
  if (!runningExecId) return;

  try {
    await transport.cancelExecution(runningExecId);
  } catch (err) {
    notify(errorMessage(err, 'Failed to stop load test'), 'error');
  }
}

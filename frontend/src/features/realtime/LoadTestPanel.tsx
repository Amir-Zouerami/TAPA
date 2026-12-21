import { useState, useEffect } from 'react';
import { Play, Square, Activity, SlidersHorizontal } from 'lucide-react';

import { MethodBadge } from '@/shared/ui/MethodBadge';
import { NumberInput } from '@/shared/ui/NumberInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { SavedLoadTestReport } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { LoadTestRunsBar } from './LoadTestRunsBar';
import { buildLoadTestConfig } from './loadTestConfig';
import { LoadTestReportView } from './LoadTestReportView';
import { LoadTestAdvancedFields } from './LoadTestAdvancedFields';
import { stopLoadTest, startLoadTest, useLoadTestStore } from './loadTestStore';
import {
  cardClass,
  inputClass,
  dangerButtonClass,
  primaryButtonClass,
} from './classes';
import {
  LOAD_MAX_ITERATIONS,
  LOAD_MAX_DURATION_SEC,
  LOAD_MAX_VIRTUAL_USERS,
} from './constants';

/**
 * Concurrent Go virtual-user Load & Stress Testing panel with live streaming telemetry,
 * ramp-up/warmup/think-time/RPS-cap controls, SLA thresholds, baseline comparison, and charts.
 * Runs continue when the user switches sub-tabs; only Stop cancels them.
 */
export function LoadTestPanel() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const tabs = useWorkspaceStore((s) => s.tabs);
  const activeTabId = useWorkspaceStore((s) => s.activeTabId);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const { draft, patch } = useLoadTestStore();
  const [savedReports, setSavedReports] = useState<SavedLoadTestReport[]>([]);

  useEffect(() => {
    if (!transport) return;
    let active = true;
    void transport
      .listLoadTestReports()
      .then((items) => {
        if (active) setSavedReports(items);
      })
      .catch(() => {
        // Non-fatal if storage backend does not support saved reports.
      });
    return () => {
      active = false;
    };
  }, [transport]);

  if (!snapshot) return null;

  const {
    selectedReqId,
    virtualUsers,
    mode,
    durationSec,
    iterations,
    showAdvanced,
    runningExecId,
    liveReport,
    report,
    history,
    baselineId,
  } = draft;

  const activeTab = tabs.find((t) => t.id === activeTabId) ?? null;
  const savedRequests = snapshot.requests;

  const targetRequest =
    (activeTab && activeTab.request.id === selectedReqId
      ? activeTab.request
      : savedRequests.find((r) => r.id === selectedReqId)) ??
    activeTab?.request ??
    savedRequests[0];

  const notify = (message: string, kind: 'success' | 'error') => {
    showToast(message, kind);
  };

  const launchTest = () => {
    if (!transport || !targetRequest || runningExecId) return;

    void startLoadTest({
      transport,
      notify,
      label: `${targetRequest.method} ${targetRequest.name}`,
      config: buildLoadTestConfig(draft, targetRequest, activeEnvId),
    });
  };

  const handleRun = () => {
    if (!transport || !targetRequest || runningExecId) return;

    launchTest();
  };

  const optionLabel = (r: {
    id: string;
    method: string;
    name: string;
    url: string;
  }) => {
    const isActive = activeTab?.request.id === r.id;
    const source = isActive ? activeTab.request : r;
    return `[${source.method}] ${source.name} — ${source.url}${
      isActive && activeTab.dirty ? ' (unsaved edits)' : ''
    }`;
  };

  const displayedReport = runningExecId ? liveReport : report;
  const baselineEntry = baselineId
    ? (history.find((h) => h.id === baselineId) ??
      savedReports.find((s) => s.id === baselineId))
    : undefined;

  const handleSaveReport = async (name: string) => {
    if (!transport || !displayedReport || !targetRequest) return;
    try {
      const saved = await transport.saveLoadTestReport({
        id: '',
        name,
        requestId: targetRequest.id,
        requestName: targetRequest.name,
        method: targetRequest.method,
        url: targetRequest.url,
        config: buildLoadTestConfig(draft, targetRequest, activeEnvId),
        report: displayedReport,
        createdAt: new Date().toISOString(),
      });
      setSavedReports((prev) => [saved, ...prev.filter((s) => s.id !== saved.id)]);
      notify(`Saved report "${name}"`, 'success');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save report', 'error');
    }
  };

  const handleDeleteSaved = async (id: string) => {
    if (!transport) return;
    try {
      await transport.deleteLoadTestReport(id);
      setSavedReports((prev) => prev.filter((s) => s.id !== id));
      if (baselineId === id) {
        patch({ baselineId: null });
      }
      notify('Deleted saved report', 'success');
    } catch (err) {
      notify(
        err instanceof Error ? err.message : 'Failed to delete saved report',
        'error',
      );
    }
  };

  return (
    <div className="flex flex-1 flex-col gap-4 overflow-y-auto p-4 text-xs">
      <div className={`flex flex-col gap-3 p-4 ${cardClass}`}>
        <div className="flex flex-wrap items-end gap-3">
          <div className="flex min-w-[240px] flex-1 flex-col gap-1">
            <span className="font-medium text-muted">
              Target Request
            </span>
            <CustomSelect
              ariaLabel="Target Request"
              value={targetRequest?.id ?? ''}
              disabled={Boolean(runningExecId)}
              options={[
                ...(activeTab &&
                !savedRequests.some((r) => r.id === activeTab.id)
                  ? [
                      {
                        value: activeTab.id,
                        label: `[Unsaved Tab] ${activeTab.request.method} ${activeTab.request.name}`,
                      },
                    ]
                  : []),
                ...savedRequests.map((r) => ({
                  value: r.id,
                  label: optionLabel(r),
                })),
              ]}
              onChange={(val) => {
                patch({ selectedReqId: val });
              }}
              menuMinWidth="320px"
            />
          </div>

          <label className="flex flex-col gap-1">
            <span className="font-medium text-muted">
              Virtual Users
            </span>
            <NumberInput
              label="Virtual Users"
              min={1}
              max={LOAD_MAX_VIRTUAL_USERS}
              disabled={Boolean(runningExecId)}
              value={virtualUsers}
              onCommit={(val) => {
                patch({ virtualUsers: val });
              }}
              className={`w-24 font-mono ${inputClass}`}
            />
          </label>

          <div className="flex flex-col gap-1">
            <span className="font-medium text-muted">Mode</span>
            <CustomSelect
              ariaLabel="Mode"
              value={mode}
              disabled={Boolean(runningExecId)}
              options={[
                { value: 'duration', label: 'Duration (s)' },
                { value: 'iterations', label: 'Iterations' },
              ]}
              onChange={(val) => {
                patch({ mode: val });
              }}
              menuMinWidth="150px"
            />
          </div>

          {mode === 'duration' ? (
            <label className="flex flex-col gap-1">
              <span className="font-medium text-muted">Seconds</span>
              <NumberInput
                label="Seconds"
                min={1}
                max={LOAD_MAX_DURATION_SEC}
                disabled={Boolean(runningExecId)}
                value={durationSec}
                onCommit={(val) => {
                  patch({ durationSec: val });
                }}
                className={`w-20 font-mono ${inputClass}`}
              />
            </label>
          ) : (
            <label className="flex flex-col gap-1">
              <span className="font-medium text-muted">Requests</span>
              <NumberInput
                label="Requests"
                min={1}
                max={LOAD_MAX_ITERATIONS}
                disabled={Boolean(runningExecId)}
                value={iterations}
                onCommit={(val) => {
                  patch({ iterations: val });
                }}
                className={`w-24 font-mono ${inputClass}`}
              />
            </label>
          )}

          <button
            type="button"
            onClick={() => {
              patch({ showAdvanced: !showAdvanced });
            }}
            className={`inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 font-semibold transition-colors ${
              showAdvanced
                ? 'border-accent bg-accent-soft text-accent-ink'
                : 'border-line-strong bg-surface text-muted hover:text-ink'
            }`}
          >
            <SlidersHorizontal className="h-3.5 w-3.5" />
            Profile
          </button>

          {runningExecId ? (
            <button
              type="button"
              onClick={() => {
                if (transport) void stopLoadTest(transport, notify);
              }}
              className={dangerButtonClass}
            >
              <Square className="h-3.5 w-3.5" />
              Stop
            </button>
          ) : (
            <button
              type="button"
              onClick={handleRun}
              disabled={!targetRequest}
              className={primaryButtonClass}
            >
              <Play className="h-3.5 w-3.5" />
              Run Load Test
            </button>
          )}
        </div>

        {showAdvanced && (
          <LoadTestAdvancedFields
            draft={draft}
            disabled={Boolean(runningExecId)}
            patch={patch}
          />
        )}
      </div>

      {targetRequest && (
        <div className="flex items-center gap-2 text-subtle">
          <MethodBadge method={targetRequest.method} />
          <span className="truncate font-mono">{targetRequest.url}</span>
        </div>
      )}

      <LoadTestRunsBar
        history={history}
        savedReports={savedReports}
        report={report}
        baselineId={baselineId}
        patch={patch}
        onDeleteSaved={(id) => {
          void handleDeleteSaved(id);
        }}
      />

      {displayedReport ? (
        <LoadTestReportView
          report={displayedReport}
          baseline={baselineEntry?.report ?? null}
          running={Boolean(runningExecId)}
          transport={transport}
          onSaveReport={handleSaveReport}
          notify={notify}
        />
      ) : runningExecId ? (
        <div
          className={`flex flex-1 flex-col items-center justify-center gap-2 p-10 text-muted ${cardClass}`}
        >
          <Activity className="h-8 w-8 animate-pulse text-accent" />
          <div className="font-medium text-ink">Starting virtual users…</div>
          <div>Live metrics and graphs will appear momentarily.</div>
        </div>
      ) : (
        <div
          className={`flex flex-1 flex-col items-center justify-center gap-2 p-10 text-muted ${cardClass}`}
        >
          <Activity className="h-8 w-8 opacity-40" />
          <div className="font-medium text-ink">Ready to load test</div>
          <div>
            Choose a request, virtual users, and duration (or iterations), then
            click Run Load Test to see live graphs and latency percentiles.
          </div>
        </div>
      )}
    </div>
  );
}

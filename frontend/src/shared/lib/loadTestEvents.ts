import { Events } from '@wailsio/runtime';

import type {
  LoadTestReport,
  LoadTestProgressEvent,
} from '@/shared/types/domain';

function normalizeReport(raw: Partial<LoadTestReport>): LoadTestReport {
  return {
    totalRequests: raw.totalRequests ?? 0,
    successCount: raw.successCount ?? 0,
    errorCount: raw.errorCount ?? 0,
    errorRatePct: raw.errorRatePct ?? 0,
    elapsedMs: raw.elapsedMs ?? 0,
    rps: raw.rps ?? 0,
    totalBytes: raw.totalBytes ?? 0,
    bytesPerSec: raw.bytesPerSec ?? 0,
    minMs: raw.minMs ?? 0,
    avgMs: raw.avgMs ?? 0,
    p50Ms: raw.p50Ms ?? 0,
    p90Ms: raw.p90Ms ?? 0,
    p95Ms: raw.p95Ms ?? 0,
    p99Ms: raw.p99Ms ?? 0,
    p999Ms: raw.p999Ms ?? 0,
    maxMs: raw.maxMs ?? 0,
    statusCounts: raw.statusCounts ?? {},
    errorCounts: raw.errorCounts ?? {},
    errorPayloads: raw.errorPayloads ?? {},
    sampleErrors: Array.isArray(raw.sampleErrors) ? raw.sampleErrors : [],
    timeline: Array.isArray(raw.timeline) ? raw.timeline : [],
    histogram: Array.isArray(raw.histogram) ? raw.histogram : [],
    thresholds: Array.isArray(raw.thresholds) ? raw.thresholds : [],
    activeVUs: raw.activeVUs ?? 0,
    warmupActive: raw.warmupActive ?? false,
    done: raw.done ?? false,
    progressPct: raw.progressPct ?? 0,
  };
}

/**
 * Subscribes to live load-test telemetry snapshots streamed from the Go runner over Wails events.
 * Returns an unsubscribe function safe to call outside a Wails host (tests / browser previews).
 */
export function subscribeLoadTestProgress(
  handler: (event: LoadTestProgressEvent) => void,
): () => void {
  try {
    return Events.On('tapa:loadtest', (ev) => {
      const payload = ev.data as
        | { executionId?: string; report?: Partial<LoadTestReport> }
        | undefined;
      if (
        payload &&
        typeof payload.executionId === 'string' &&
        payload.report
      ) {
        handler({
          executionId: payload.executionId,
          report: normalizeReport(payload.report),
        });
      }
    });
  } catch {
    return () => undefined;
  }
}

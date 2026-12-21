import type {
  HttpRequest,
  LoadTestConfig,
  LoadTestThresholds,
} from '@/shared/types/domain';

import type { LoadTestDraft } from './loadTestStore';

function parseOptionalNumber(raw: string): number | undefined {
  const trimmed = raw.trim();
  if (trimmed === '') return undefined;
  const n = Number(trimmed);
  return Number.isFinite(n) && n >= 0 ? n : undefined;
}

function buildThresholds(draft: LoadTestDraft): LoadTestThresholds | undefined {
  const maxErrorRatePct = parseOptionalNumber(draft.thresholdErrorRate);
  const maxP95Ms = parseOptionalNumber(draft.thresholdP95);
  const maxP99Ms = parseOptionalNumber(draft.thresholdP99);
  const minRps = parseOptionalNumber(draft.thresholdMinRps);
  if (
    maxErrorRatePct === undefined &&
    maxP95Ms === undefined &&
    maxP99Ms === undefined &&
    minRps === undefined
  ) {
    return undefined;
  }
  return { maxErrorRatePct, maxP95Ms, maxP99Ms, minRps };
}

/** Turns the form draft into the backend run configuration. */
export function buildLoadTestConfig(
  draft: LoadTestDraft,
  request: HttpRequest,
  activeEnvId: string,
): LoadTestConfig {
  return {
    request,
    activeEnvId,
    virtualUsers: draft.virtualUsers,
    durationSec: draft.mode === 'duration' ? draft.durationSec : 0,
    iterations: draft.mode === 'iterations' ? draft.iterations : 0,
    rampUpSec: draft.rampUpSec,
    warmupSec: draft.warmupSec,
    thinkTimeMs: draft.thinkTimeMs,
    thinkTimeJitterMs: draft.thinkTimeJitterMs,
    maxRps: draft.maxRps,
    thresholds: buildThresholds(draft),
  };
}

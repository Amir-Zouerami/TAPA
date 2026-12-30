import { Download, BookmarkPlus } from 'lucide-react';

import { Skeleton } from '@/shared/ui/Skeleton';
import { errorMessage } from '@/shared/lib/errors';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { suggestResponseFilename } from '@/shared/lib/responseFilename';

import { statusTone } from './statusTone';
import { useExamplesActions } from './useExamplesActions';

const LABEL = 'text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase';

const ACTION =
  'inline-flex h-[30px] items-center gap-1.5 rounded-[9px] px-2.5 text-[12px] font-semibold text-muted transition-colors hover:bg-sunken hover:text-ink disabled:cursor-not-allowed disabled:opacity-45 disabled:hover:bg-transparent disabled:hover:text-muted';

/** A placeholder the height of a metric value. */
function MetricSkeleton({ width }: { width: string }) {
  return (
    <span className="flex h-[21px] items-center">
      <Skeleton width={width} height="14px" />
    </span>
  );
}

interface ResponseMetricsBarProps {
  /** The response, or null while the request is still running. */
  result: ExecutionResult | null;
  /** Show placeholders for the numbers and disable the actions that need a response. */
  loading?: boolean;
  /** Whether this request has had tests, so a placeholder is shown for them while loading. */
  hadTests?: boolean;
  requestId: string;
  collectionId: string;
}

/** Status, timing, size and test summary, plus the Save Example action. */
export function ResponseMetricsBar({
  result,
  loading = false,
  hadTests = false,
  requestId,
  collectionId,
}: ResponseMetricsBarProps) {
  const { busy, saveExample } = useExamplesActions(requestId, collectionId);
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const saveToFile = async () => {
    if (!transport || !result) return;

    try {
      const path = await transport.saveResponseToFile(
        result.executedAt,
        suggestResponseFilename(result),
      );

      if (path) showToast(`Saved response to ${path}`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Could not save the response'), 'error');
    }
  };

  const assertions = result?.scriptOutput.assertions ?? [];
  const passed = assertions.filter((a) => a.passed).length;

  return (
    <div className="flex flex-wrap items-center justify-between gap-4 px-5 pt-4 pb-2">
      <div className="flex flex-wrap items-center gap-6">
        <div className="flex flex-col">
          <small className={LABEL}>Status</small>
          {result ? (
            <b
              className={`font-mono text-[14px] font-extrabold ${
                statusTone(result.statusCode) === 'ok'
                  ? 'text-ok'
                  : statusTone(result.statusCode) === 'danger'
                    ? 'text-danger'
                    : statusTone(result.statusCode) === 'warn'
                      ? 'text-warn'
                      : 'text-ink'
              }`}
            >
              {result.statusCode} {result.statusText.replace(/^\d+\s*/, '')}
            </b>
          ) : (
            <MetricSkeleton width="64px" />
          )}
        </div>

        <div className="flex flex-col">
          <small className={LABEL}>Time</small>
          {result ? (
            <b className="font-mono text-[14px] font-extrabold text-ink">
              {result.timing.totalMs.toFixed(0)}{' '}
              <span className="text-[11px] font-medium text-muted">ms</span>
            </b>
          ) : (
            <MetricSkeleton width="48px" />
          )}
        </div>

        <div className="flex flex-col">
          <small className={LABEL}>Size</small>
          {result ? (
            <b className="font-mono text-[14px] font-extrabold text-ink">
              {(result.sizeBytes / 1024).toFixed(1)}{' '}
              <span className="text-[11px] font-medium text-muted">KB</span>
            </b>
          ) : (
            <MetricSkeleton width="44px" />
          )}
        </div>

        {(assertions.length > 0 || (!result && hadTests)) && (
          <div className="flex flex-col">
            <small className={LABEL}>Tests</small>
            {result ? (
              <b
                className={`font-mono text-[14px] font-extrabold ${
                  passed === assertions.length ? 'text-ok' : 'text-danger'
                }`}
              >
                {passed} / {assertions.length}
              </b>
            ) : (
              <MetricSkeleton width="36px" />
            )}
          </div>
        )}
      </div>

      <div className="flex items-center gap-2">
        <button
          type="button"
          disabled={loading || !result}
          onClick={() => {
            void saveToFile();
          }}
          className={ACTION}
          title="Save the complete response body to a file"
        >
          <Download className="h-3.5 w-3.5" />
          Save to file
        </button>

        <button
          type="button"
          disabled={busy || loading || !result}
          aria-busy={busy}
          onClick={() => {
            if (result) saveExample(result);
          }}
          className={ACTION}
        >
          <BookmarkPlus className="h-3.5 w-3.5" />
          Save example
        </button>
      </div>
    </div>
  );
}

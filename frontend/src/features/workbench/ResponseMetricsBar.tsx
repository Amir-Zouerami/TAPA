import { Download, BookmarkPlus } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { suggestResponseFilename } from '@/shared/lib/responseFilename';

import { statusTone } from './statusTone';
import { useExamplesActions } from './useExamplesActions';

interface ResponseMetricsBarProps {
  result: ExecutionResult;
  requestId: string;
  collectionId: string;
}

/** Status, timing, size and test summary, plus the Save Example action. */
export function ResponseMetricsBar({
  result,
  requestId,
  collectionId,
}: ResponseMetricsBarProps) {
  const { busy, saveExample } = useExamplesActions(requestId, collectionId);
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const saveToFile = async () => {
    if (!transport) return;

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

  const assertions = result.scriptOutput.assertions;
  const passed = assertions.filter((a) => a.passed).length;

  return (
    <div className="flex flex-wrap items-center justify-between gap-4 px-5 pt-4 pb-2">
      <div className="flex flex-wrap items-center gap-6">
        <div className="flex flex-col">
          <small className="text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
            Status
          </small>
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
        </div>

        <div className="flex flex-col">
          <small className="text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
            Time
          </small>
          <b className="font-mono text-[14px] font-extrabold text-ink">
            {result.timing.totalMs.toFixed(0)}{' '}
            <span className="text-[11px] font-medium text-muted">ms</span>
          </b>
        </div>

        <div className="flex flex-col">
          <small className="text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
            Size
          </small>
          <b className="font-mono text-[14px] font-extrabold text-ink">
            {(result.sizeBytes / 1024).toFixed(1)}{' '}
            <span className="text-[11px] font-medium text-muted">KB</span>
          </b>
        </div>

        {assertions.length > 0 && (
          <div className="flex flex-col">
            <small className="text-[10.5px] font-bold tracking-[0.07em] text-muted uppercase">
              Tests
            </small>
            <b
              className={`font-mono text-[14px] font-extrabold ${
                passed === assertions.length ? 'text-ok' : 'text-danger'
              }`}
            >
              {passed} / {assertions.length}
            </b>
          </div>
        )}
      </div>

      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => {
            void saveToFile();
          }}
          className="inline-flex h-[30px] items-center gap-1.5 rounded-[9px] px-2.5 text-[12px] font-semibold text-muted transition-colors hover:bg-sunken hover:text-ink"
          title="Save the complete response body to a file"
        >
          <Download className="h-3.5 w-3.5" />
          Save to file
        </button>

        <button
          type="button"
          disabled={busy}
          aria-busy={busy}
          onClick={() => {
            void saveExample(result);
          }}
          className="inline-flex h-[30px] items-center gap-1.5 rounded-[9px] px-2.5 text-[12px] font-semibold text-muted transition-colors hover:bg-sunken hover:text-ink"
        >
          <BookmarkPlus className="h-3.5 w-3.5" />
          Save example
        </button>
      </div>
    </div>
  );
}

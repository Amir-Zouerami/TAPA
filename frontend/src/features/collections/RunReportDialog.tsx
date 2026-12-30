import { btn } from '@/shared/ui/buttonStyles';
import { MethodBadge } from '@/shared/ui/MethodBadge';
import { ModalDialog } from '@/shared/ui/ModalDialog';
import { AssertionRow } from '@/shared/ui/AssertionList';
import type { CollectionRunReport } from '@/shared/types/domain';

interface RunReportDialogProps {
  report: CollectionRunReport;
  onClose: () => void;
}

/** Status colour class by HTTP class; 0 means the request never completed. */
function statusTone(code: number): string {
  if (code === 0 || code >= 400) return 'text-danger-ink';
  if (code >= 300) return 'text-muted';

  return 'text-ok-ink';
}

/** Modal summary of a finished collection run. */
export function RunReportDialog({ report, onClose }: RunReportDialogProps) {
  return (
    <ModalDialog
      label="Collection Run Report"
      onClose={onClose}
      className="max-w-2xl"
    >
      <div className="flex items-center justify-between border-b border-line px-4 py-3">
        <div>
          <h3 className="text-sm font-semibold text-ink">
            Collection Run — {report.collectionName}
          </h3>
          {report.cancelled && (
            <p className="text-xs font-medium text-warn-ink">
              The run was stopped before it finished.
            </p>
          )}
          <p className="text-xs text-subtle">
            {report.totalRequests} requests
            {report.iterations
              ? ` over ${String(report.iterations)} data rows`
              : ''}{' '}
            in {report.durationMs.toFixed(1)} ms ·{' '}
            <span className="text-ok-ink">
              {report.passedAssertions} passed
            </span>{' '}
            ·{' '}
            <span className="text-danger-ink">
              {report.failedAssertions} failed
            </span>
          </p>
        </div>

        <button type="button" onClick={onClose} className={btn.secondary}>
          Close
        </button>
      </div>

      <div className="flex flex-1 flex-col gap-2 overflow-y-auto p-3">
        {report.items.map((item) => (
          <div
            key={`${String(item.iteration ?? 0)}:${item.requestId}`}
            className="rounded-md border border-line bg-canvas px-3 py-2 text-xs"
          >
            <div className="flex items-center justify-between">
              <div className="flex min-w-0 items-center gap-2">
                {item.iteration !== undefined && (
                  <span
                    className="shrink-0 rounded bg-sunken px-1.5 py-0.5 font-mono text-[10px] text-muted"
                    title={`Data row ${String(item.iteration)}`}
                  >
                    #{item.iteration}
                  </span>
                )}
                <MethodBadge method={item.method} compact />
                <span className="truncate font-medium text-ink">
                  {item.requestName}
                </span>
              </div>

              <div className="flex shrink-0 items-center gap-3 font-mono">
                {item.error ? (
                  <span className="text-danger-ink">{item.error}</span>
                ) : (
                  <>
                    <span className={statusTone(item.statusCode)}>
                      {item.statusCode}
                    </span>
                    <span className="text-subtle">
                      {item.durationMs.toFixed(0)} ms
                    </span>
                    <span className="text-muted">
                      {item.passedAssertions}/
                      {item.passedAssertions + item.failedAssertions}
                    </span>
                  </>
                )}
              </div>
            </div>

            {item.assertions.some((a) => !a.passed) && (
              <div className="mt-1 flex flex-col divide-y divide-line border-t border-line">
                {item.assertions
                  .filter((a) => !a.passed)
                  .map((a, i) => (
                    <AssertionRow
                      key={`${a.name}-${String(i)}`}
                      assertion={a}
                    />
                  ))}
              </div>
            )}
          </div>
        ))}
      </div>
    </ModalDialog>
  );
}

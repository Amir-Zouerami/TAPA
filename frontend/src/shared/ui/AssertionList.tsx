import { useState } from 'react';
import { XCircle, ChevronRight, CheckCircle2 } from 'lucide-react';

import type { AssertionResult } from '@/shared/types/domain';

/** A unified diff: removed (expected) lines in green, added (received) lines in red. */
export function DiffView({ diff }: { diff: string }) {
  return (
    <pre
      aria-label="Difference between expected and received"
      className="overflow-x-auto rounded-md bg-sunken p-3 font-mono text-[12px] leading-relaxed"
    >
      {diff.split('\n').map((line, i) => {
        const tone = line.startsWith('-')
          ? 'text-ok'
          : line.startsWith('+')
            ? 'text-danger'
            : 'text-muted';

        return (
          <div key={String(i)} className={tone}>
            {line === '' ? ' ' : line}
          </div>
        );
      })}
    </pre>
  );
}

/**
 * One test result. A passing test is a single line. A failing test shows why, and when two
 * values were compared, the expected and received values and a diff.
 */
export function AssertionRow({ assertion }: { assertion: AssertionResult }) {
  const hasText = (v: string | undefined) => v !== undefined && v !== '';
  const hasValues = hasText(assertion.expected) || hasText(assertion.actual);
  const hasDetails = !assertion.passed && (hasValues || hasText(assertion.diff));
  const [open, setOpen] = useState(true);

  return (
    <div className="flex flex-col gap-2 py-2">
      <div className="flex items-start gap-2">
        {assertion.passed ? (
          <CheckCircle2
            className="mt-0.5 h-4 w-4 shrink-0 text-ok"
            aria-label="Passed"
          />
        ) : (
          <XCircle
            className="mt-0.5 h-4 w-4 shrink-0 text-danger"
            aria-label="Failed"
          />
        )}

        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <div className="flex items-center gap-2">
            <span className="text-[13px] font-semibold text-ink">
              {assertion.name}
            </span>
            {hasDetails && (
              <button
                type="button"
                aria-expanded={open}
                onClick={() => {
                  setOpen((v) => !v);
                }}
                className="flex items-center gap-0.5 rounded text-[11.5px] font-semibold text-muted hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
              >
                <ChevronRight
                  className={`h-3.5 w-3.5 transition-transform ${open ? 'rotate-90' : ''}`}
                />
                Details
              </button>
            )}
          </div>

          {assertion.error && (
            <div className="font-mono text-[12px] text-danger">
              {assertion.error}
            </div>
          )}

          {hasDetails && open && (
            <div className="mt-1 flex flex-col gap-2">
              {hasValues && (
                <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 font-mono text-[12px]">
                  <dt className="text-muted">Expected</dt>
                  <dd className="min-w-0 break-all text-ink">
                    {assertion.expected}
                  </dd>
                  <dt className="text-muted">Received</dt>
                  <dd className="min-w-0 break-all text-ink">
                    {assertion.actual}
                  </dd>
                </dl>
              )}

              {hasText(assertion.diff) && assertion.diff !== undefined && (
                <DiffView diff={assertion.diff} />
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

import { AssertionRow } from '@/shared/ui/AssertionList';
import type { ExecutionResult } from '@/shared/types/domain';

import { toneBox } from './styles';

/** Script assertions, script errors and console output. */
export function TestsTab({ result }: { result: ExecutionResult }) {
  const { scriptOutput } = result;

  return (
    <div className="flex flex-col gap-3 p-4 text-xs">
      {scriptOutput.scriptError && (
        <div
          role="alert"
          className={`rounded border p-3 font-mono ${toneBox.danger}`}
        >
          {scriptOutput.scriptError}
        </div>
      )}

      {scriptOutput.assertions.length > 0 && (
        <div className="flex flex-col divide-y divide-line">
          {scriptOutput.assertions.map((a, idx) => (
            <AssertionRow key={`${a.name}-${String(idx)}`} assertion={a} />
          ))}
        </div>
      )}

      {scriptOutput.consoleLogs.length > 0 && (
        <div className="rounded border border-line bg-canvas p-3 font-mono">
          <div className="mb-1 text-subtle">Console Output</div>
          {scriptOutput.consoleLogs.map((line, i) => (
            <div key={String(i)} className="text-muted">
              &gt; {line}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

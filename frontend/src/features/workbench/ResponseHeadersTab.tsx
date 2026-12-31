import { FIELD_HEADING_CLASS } from '@/shared/ui/Field';
import type { KeyValue, ExecutionResult } from '@/shared/types/domain';

function PairTable({ rows, keyLabel }: { rows: KeyValue[]; keyLabel: string }) {
  return (
    <table className="w-full border-collapse text-xs">
      <thead>
        <tr className="border-b border-line text-left text-subtle">
          <th className="py-1.5 pr-3">{keyLabel}</th>
          <th className="py-1.5">Value</th>
        </tr>
      </thead>
      <tbody className="divide-y divide-line/60 font-mono">
        {rows.map((row) => (
          <tr key={row.id}>
            <td className="py-1.5 pr-3 font-semibold text-muted">
              {row.key}
            </td>
            <td className="py-1.5 break-all text-ink">{row.value}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

/** Response headers and cookies tables. */
export function ResponseHeadersTab({ result }: { result: ExecutionResult }) {
  return (
    <div className="flex flex-col gap-5 p-3">
      <div>
        <h4 className={FIELD_HEADING_CLASS}>
          Response Headers ({result.headers.length})
        </h4>
        <PairTable rows={result.headers} keyLabel="Header" />
      </div>

      {result.cookies.length > 0 && (
        <div>
          <h4 className={FIELD_HEADING_CLASS}>
            Response Cookies ({result.cookies.length})
          </h4>
          <PairTable rows={result.cookies} keyLabel="Name" />
        </div>
      )}
    </div>
  );
}

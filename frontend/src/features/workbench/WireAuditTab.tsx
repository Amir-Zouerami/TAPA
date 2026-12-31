import { toneText } from '@/shared/ui/toneStyles';
import type { ExecutionResult } from '@/shared/types/domain';

/** The request exactly as it went over the wire. */
export function WireAuditTab({ result }: { result: ExecutionResult }) {
  const { wireAudit } = result;

  return (
    <div className="flex flex-col gap-3 p-4 font-mono text-xs">
      <div className="rounded border border-line bg-canvas p-3">
        <div className="text-subtle">Resolved Wire Request</div>
        <div className="mt-1 font-semibold text-ink">
          {wireAudit.method} {wireAudit.url}
        </div>
      </div>

      <div className="rounded border border-line bg-canvas p-3">
        <div className="text-subtle">Proxy</div>
        <div className="mt-1 font-semibold text-ink">
          {result.proxyUsed ? result.proxyUsed : 'Direct connection (no proxy)'}
        </div>
      </div>

      <div className="rounded border border-line bg-canvas p-3">
        <div className="mb-1.5 text-subtle">Sent Headers</div>
        {wireAudit.headers.map((h) => (
          <div key={h.id} className="flex gap-2">
            <span className={toneText.warn}>{h.key}:</span>
            <span className="break-all text-ink">{h.value}</span>
          </div>
        ))}
      </div>

      {wireAudit.bodyPreview && (
        <div className="rounded border border-line bg-canvas p-3">
          <div className="mb-1 text-subtle">Sent Body Preview</div>
          <pre className="whitespace-pre-wrap text-ink">
            {wireAudit.bodyPreview}
          </pre>
        </div>
      )}
    </div>
  );
}

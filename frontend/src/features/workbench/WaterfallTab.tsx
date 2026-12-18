import type { ExecutionResult } from '@/shared/types/domain';

/** Timing phase colours, taken from theme tokens so both themes stay legible. */
const PHASE_COLORS = {
  dns: 'bg-info',
  tcp: 'bg-warn',
  tls: 'bg-violet',
  ttfb: 'bg-ok',
  download: 'bg-teal',
} as const;

/** Visual request timing breakdown and redirect hop list. */
export function WaterfallTab({ result }: { result: ExecutionResult }) {
  const { timing } = result;
  const reused = timing.connectionReused;
  const phases = [
    { label: 'DNS Lookup', ms: timing.dnsLookupMs, color: PHASE_COLORS.dns },
    { label: 'TCP Connect', ms: timing.tcpConnectMs, color: PHASE_COLORS.tcp },
    {
      label: 'TLS Handshake',
      ms: timing.tlsHandshakeMs,
      color: PHASE_COLORS.tls,
    },
    {
      label: 'TTFB (Server Wait)',
      ms: timing.ttfbMs,
      color: PHASE_COLORS.ttfb,
    },
    {
      label: 'Content Download',
      ms: timing.downloadMs,
      color: PHASE_COLORS.download,
    },
  ];
  const maxMs = Math.max(timing.totalMs, 1);

  return (
    <div className="flex flex-col gap-4 p-4">
      {reused && (
        <p className="rounded border border-line bg-canvas px-3 py-1.5 text-[11px] text-muted">
          Connection reused from an earlier request, so DNS lookup, TCP connect
          and TLS handshake were skipped (they show 0 ms by design).
        </p>
      )}

      <div className="flex flex-col gap-2.5">
        {phases.map((p) => {
          const pct = Math.min(100, Math.max(2, (p.ms / maxMs) * 100));

          return (
            <div
              key={p.label}
              className="grid grid-cols-12 items-center gap-2 text-xs"
            >
              <span className="col-span-4 text-muted">{p.label}</span>
              <div className="col-span-6 h-2.5 overflow-hidden rounded-full bg-canvas">
                <div
                  className={`h-full rounded-full ${p.color}`}
                  style={{ width: `${String(pct)}%` }}
                />
              </div>
              <span className="col-span-2 text-right font-mono text-ink">
                {p.ms.toFixed(2)} ms
              </span>
            </div>
          );
        })}
      </div>

      {result.redirectHops.length > 0 && (
        <div className="rounded-md border border-line bg-canvas p-3">
          <h4 className="mb-2 text-xs font-semibold text-ink">
            Redirect Hops ({result.redirectHops.length})
          </h4>
          <div className="flex flex-col gap-1 font-mono text-xs">
            {result.redirectHops.map((hop, idx) => (
              <div
                key={`${hop.url}-${String(idx)}`}
                className="flex justify-between gap-2"
              >
                <span className="truncate text-muted">
                  {hop.statusCode} → {hop.url}
                </span>
                <span className="shrink-0 text-subtle">
                  {hop.durationMs.toFixed(1)} ms
                </span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

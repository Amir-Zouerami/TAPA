import { EmptyState } from '@/shared/ui/EmptyState';
import { sectionCardClassName } from '@/shared/ui/SectionCard';
import type { LoadTestHistogramBucket } from '@/shared/types/domain';


/** Bar chart displaying sampled response latency distribution. */
export function LatencyHistogram({
  buckets,
}: {
  buckets: LoadTestHistogramBucket[];
}) {
  const maxCount = Math.max(1, ...buckets.map((b) => b.count));

  return (
    <div className={`p-3 ${sectionCardClassName()}`}>
      <div className="mb-2 text-[11px] font-semibold text-ink">
        Latency Distribution
      </div>
      {buckets.length === 0 ? (
        <EmptyState variant="inlineMuted">No samples yet.</EmptyState>
      ) : (
        <div className="flex flex-col gap-1.5">
          {buckets.map((b) => {
            const pct = (b.count / maxCount) * 100;
            return (
              <div key={b.label} className="flex items-center gap-2 font-mono">
                <div className="w-[74px] shrink-0 text-right text-[10.5px] text-muted">
                  {b.label}
                </div>
                <div className="h-3.5 flex-1 overflow-hidden rounded bg-sunken">
                  <div
                    className="h-full rounded transition-all"
                    style={{
                      width: `${String(Math.max(pct, b.count > 0 ? 2 : 0))}%`,
                      background: 'var(--cl-accent)',
                    }}
                  />
                </div>
                <div className="w-12 shrink-0 text-right text-[10.5px] text-ink">
                  {b.count}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

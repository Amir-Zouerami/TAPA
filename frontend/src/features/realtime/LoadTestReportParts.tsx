import { toneText } from '@/shared/ui/toneStyles';
import type { LoadTestReport } from '@/shared/types/domain';
import { sectionCardClassName } from '@/shared/ui/SectionCard';


export function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${String(Math.round(bytes))} B`;
}

export function deltaLabel(
  current: number,
  baseline: number | undefined,
  unit: string,
  higherIsBetter: boolean,
): { text: string; className: string } | null {
  if (baseline === undefined || baseline === 0) return null;
  const diff = current - baseline;
  if (Math.abs(diff) < 0.05) return null;
  const sign = diff > 0 ? '+' : '';
  const good = higherIsBetter ? diff > 0 : diff < 0;
  return {
    text: `${sign}${diff.toFixed(1)}${unit}`,
    className: good ? toneText.ok : toneText.danger,
  };
}

export function reportToCSV(report: LoadTestReport): string {
  const rows = [
    ['offset_ms', 'active_vus', 'requests', 'errors', 'rps', 'avg_ms', 'p95_ms', 'bytes'].join(','),
    ...report.timeline.map((b) =>
      [
        b.offsetMs.toFixed(1),
        b.activeVUs,
        b.requests,
        b.errors,
        b.rps.toFixed(2),
        b.avgMs.toFixed(2),
        b.p95Ms.toFixed(2),
        b.bytes,
      ].join(','),
    ),
  ];
  return rows.join('\n');
}

export function statusBarColor(code: string): string {
  if (code.startsWith('2')) return 'var(--cl-ok)';
  if (code.startsWith('3')) return 'var(--cl-accent)';
  if (code.startsWith('4')) return 'var(--cl-warn)';
  return 'var(--cl-danger)';
}

export function Headline({
  label,
  value,
  tone,
  delta,
}: {
  label: string;
  value: string;
  tone: string;
  delta?: { text: string; className: string } | null;
}) {
  return (
    <div className={`p-3 ${sectionCardClassName()}`}>
      <div className="text-[11px] text-muted">{label}</div>
      <div className={`mt-1 font-mono text-lg font-semibold ${tone}`}>
        {value}
      </div>
      {delta && (
        <div className={`mt-0.5 font-mono text-[10.5px] ${delta.className}`}>
          {delta.text} vs baseline
        </div>
      )}
    </div>
  );
}

export function Stat({
  label,
  value,
  tone = 'text-ink',
}: {
  label: string;
  value: string;
  tone?: string;
}) {
  return (
    <div>
      <div className="text-[10px] text-muted uppercase">{label}</div>
      <div className={tone}>{value}</div>
    </div>
  );
}

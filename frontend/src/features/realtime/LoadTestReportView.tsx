import { useState } from 'react';
import { Save, XCircle, Download, CheckCircle2 } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { Banner } from '@/shared/ui/Banner';
import { ActionButton } from '@/shared/ui/Button';
import { toneText } from '@/shared/ui/toneStyles';
import type { LoadTestReport } from '@/shared/types/domain';
import { sectionCardClassName } from '@/shared/ui/SectionCard';
import type { WorkspaceTransport } from '@/shared/ports/transport';

import { LatencyHistogram } from './LatencyHistogram';
import { LatencyChart, ThroughputChart } from './LoadTestCharts';
import {
  Stat,
  Headline,
  deltaLabel,
  formatBytes,
  reportToCSV,
  statusBarColor,
} from './LoadTestReportParts';

interface LoadTestReportViewProps {
  report: LoadTestReport;
  baseline?: LoadTestReport | null;
  running: boolean;
  transport: WorkspaceTransport | null;
  onSaveReport?: (name: string) => Promise<void>;
  notify: (message: string, kind: 'success' | 'error') => void;
}

export function LoadTestReportView({
  report,
  baseline,
  running,
  transport,
  onSaveReport,
  notify,
}: LoadTestReportViewProps) {
  const [savingOpen, setSavingOpen] = useState(false);
  const [saveName, setSaveName] = useState('');
  const [saving, setSaving] = useState(false);

  const statusEntries = Object.entries(report.statusCounts).sort(([a], [b]) =>
    a.localeCompare(b),
  );
  const errorEntries = Object.entries(report.errorCounts).sort(
    ([, a], [, b]) => b - a,
  );
  const payloadEntries = Object.entries(report.errorPayloads).sort(([a], [b]) =>
    a.localeCompare(b),
  );

  const handleSaveSubmit = async () => {
    const trimmed = saveName.trim();
    if (!trimmed || !onSaveReport) return;
    setSaving(true);
    try {
      await onSaveReport(trimmed);
      setSaveName('');
      setSavingOpen(false);
    } finally {
      setSaving(false);
    }
  };
  const totalStatus = Math.max(
    1,
    statusEntries.reduce((acc, [, count]) => acc + count, 0),
  );

  const exportFile = async (kind: 'json' | 'csv') => {
    if (!transport) return;
    const content =
      kind === 'json' ? JSON.stringify(report, null, 2) : reportToCSV(report);
    const filename = `loadtest-report.${kind}`;
    try {
      const savedPath = await transport.saveTextFile(filename, content);
      if (savedPath) {
        notify(`Saved ${filename}`, 'success');
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Export failed', 'error');
    }
  };

  return (
    <div className="flex flex-col gap-3">
      {running && (
        <div className={`p-3 ${sectionCardClassName()}`}>
          <div className="mb-1.5 flex items-center justify-between gap-2 text-[11px]">
            <div className="flex items-center gap-2 font-semibold text-ink">
              <span className="h-2 w-2 animate-pulse rounded-full bg-ok" />
              {report.warmupActive ? 'Warming up…' : 'Running load test'}
              <span className="font-mono font-normal text-muted">
                {report.activeVUs} active VUs
              </span>
            </div>
            <div className="font-mono text-muted">
              {(report.elapsedMs / 1000).toFixed(1)}s ·{' '}
              {report.progressPct.toFixed(0)}%
            </div>
          </div>
          <div className="h-2 w-full overflow-hidden rounded-full bg-sunken">
            <div
              className="h-full rounded-full transition-all duration-200"
              style={{
                width: `${String(Math.min(100, Math.max(2, report.progressPct)))}%`,
                background: report.warmupActive
                  ? 'var(--cl-warn)'
                  : 'var(--cl-accent)',
              }}
            />
          </div>
        </div>
      )}

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
        <Headline
          label="Throughput"
          value={`${report.rps.toFixed(1)} req/s`}
          tone="text-accent-ink"
          delta={deltaLabel(report.rps, baseline?.rps, ' req/s', true)}
        />
        <Headline
          label="Total Requests"
          value={String(report.totalRequests)}
          tone="text-ink"
        />
        <Headline
          label="Error Rate"
          value={`${report.errorRatePct.toFixed(2)}%`}
          tone={report.errorRatePct > 0 ? toneText.danger : toneText.ok}
          delta={deltaLabel(
            report.errorRatePct,
            baseline?.errorRatePct,
            '%',
            false,
          )}
        />
        <Headline
          label="p95 Latency"
          value={`${report.p95Ms.toFixed(1)} ms`}
          tone={toneText.warn}
          delta={deltaLabel(report.p95Ms, baseline?.p95Ms, 'ms', false)}
        />
        <Headline
          label="Data Rate"
          value={`${formatBytes(report.bytesPerSec)}/s`}
          tone="text-ink"
        />
      </div>

      {report.thresholds.length > 0 && (
        <div className={`flex flex-wrap items-center gap-2 p-3 ${sectionCardClassName()}`}>
          <span className="mr-1 text-[11px] font-semibold text-muted uppercase">
            SLA Thresholds
          </span>
          {report.thresholds.map((t) => (
            <span
              key={t.metric}
              className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 font-mono text-[11px] font-semibold ${
                t.passed ? 'bg-ok-soft text-ok-ink' : 'bg-danger-soft text-danger-ink'
              }`}
            >
              {t.passed ? (
                <CheckCircle2 className="h-3 w-3" />
              ) : (
                <XCircle className="h-3 w-3" />
              )}
              {t.metric}: {t.actual} ({t.target})
            </span>
          ))}
        </div>
      )}

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <ThroughputChart timeline={report.timeline} />
        <LatencyChart timeline={report.timeline} />
      </div>

      <div className={`p-3 ${sectionCardClassName()}`}>
        <div className="mb-2 flex items-center justify-between">
          <div className="font-semibold text-ink">
            Latency Percentiles & Transfer
          </div>
          <div className="flex items-center gap-2">
            <span className="font-mono text-[11px] text-muted">
              {formatBytes(report.totalBytes)} in{' '}
              {(report.elapsedMs / 1000).toFixed(2)}s
            </span>
            {report.done && onSaveReport && (
              <>
                {savingOpen ? (
                  <div className="inline-flex items-center gap-1">
                    <Input
                      variant="bare"
                      type="text"
                      aria-label="Report name"
                      placeholder="e.g. baseline-v1"
                      value={saveName}
                      onChange={(e) => {
                        setSaveName(e.target.value);
                      }}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') void handleSaveSubmit();
                        if (e.key === 'Escape') setSavingOpen(false);
                      }}
                      className="h-6 w-36 rounded border border-line-strong bg-surface px-2 text-[11px] text-ink focus:border-accent focus:outline-none"
                    />
                    <ActionButton
                      disabled={saving || !saveName.trim()}
                      onClick={() => {
                        void handleSaveSubmit();
                      }}
                      className="inline-flex h-6 items-center gap-1 rounded border border-accent bg-accent px-2 text-[11px] font-semibold text-white disabled:opacity-50"
                    >
                      Save
                    </ActionButton>
                  </div>
                ) : (
                  <ActionButton
                    onClick={() => {
                      setSavingOpen(true);
                    }}
                    className="inline-flex h-6 items-center gap-1 rounded border border-line-strong bg-surface px-2 text-[11px] font-semibold text-ink hover:bg-hover"
                  >
                    <Save className="h-3 w-3" />
                    Save report
                  </ActionButton>
                )}
              </>
            )}
            {report.done && transport && (
              <>
                <ActionButton
                  onClick={() => {
                    void exportFile('json');
                  }}
                  className="inline-flex h-6 items-center gap-1 rounded border border-line-strong bg-surface px-2 text-[11px] font-semibold text-ink hover:bg-hover"
                >
                  <Download className="h-3 w-3" />
                  JSON
                </ActionButton>
                <ActionButton
                  onClick={() => {
                    void exportFile('csv');
                  }}
                  className="inline-flex h-6 items-center gap-1 rounded border border-line-strong bg-surface px-2 text-[11px] font-semibold text-ink hover:bg-hover"
                >
                  <Download className="h-3 w-3" />
                  CSV
                </ActionButton>
              </>
            )}
          </div>
        </div>
        <div className="grid grid-cols-4 gap-3 font-mono sm:grid-cols-8">
          <Stat label="Min" value={`${report.minMs.toFixed(1)} ms`} />
          <Stat label="Avg" value={`${report.avgMs.toFixed(1)} ms`} />
          <Stat
            label="p50"
            value={`${report.p50Ms.toFixed(1)} ms`}
            tone={toneText.ok}
          />
          <Stat label="p90" value={`${report.p90Ms.toFixed(1)} ms`} />
          <Stat
            label="p95"
            value={`${report.p95Ms.toFixed(1)} ms`}
            tone={toneText.warn}
          />
          <Stat
            label="p99"
            value={`${report.p99Ms.toFixed(1)} ms`}
            tone={toneText.danger}
          />
          <Stat
            label="p99.9"
            value={`${report.p999Ms.toFixed(1)} ms`}
            tone={toneText.danger}
          />
          <Stat label="Max" value={`${report.maxMs.toFixed(1)} ms`} />
        </div>
      </div>

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <LatencyHistogram buckets={report.histogram} />

        <div className="flex flex-col gap-3">
          {statusEntries.length > 0 && (
            <div className={`p-3 ${sectionCardClassName()}`}>
              <div className="mb-2 font-semibold text-ink">
                HTTP Status Distribution
              </div>
              <div className="flex flex-col gap-1.5 font-mono">
                {statusEntries.map(([code, count]) => {
                  const pct = (count / totalStatus) * 100;
                  return (
                    <div key={code} className="flex items-center gap-2">
                      <span className="w-10 text-[11px] font-semibold text-ink">
                        {code}
                      </span>
                      <div className="h-3 flex-1 overflow-hidden rounded bg-sunken">
                        <div
                          className="h-full rounded"
                          style={{
                            width: `${String(Math.max(pct, 2))}%`,
                            background: statusBarColor(code),
                          }}
                        />
                      </div>
                      <span className="w-20 text-right text-[10.5px] text-muted">
                        {count} ({pct.toFixed(0)}%)
                      </span>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          {errorEntries.length > 0 && (
            <Banner tone="danger" density="compact" className="p-3">
              <div className="mb-1.5 font-semibold">Errors by Category</div>
              <div className="flex flex-wrap gap-2 font-mono text-[11px]">
                {errorEntries.map(([cat, count]) => (
                  <span
                    key={cat}
                    className="rounded bg-surface/60 px-2 py-0.5 text-ink"
                  >
                    {cat}: <strong>{count}</strong>
                  </span>
                ))}
              </div>
              {report.sampleErrors.length > 0 && (
                <div className="mt-2 space-y-0.5 font-mono text-[10.5px] opacity-90">
                  {report.sampleErrors.map((err, i) => (
                    <div key={String(i)}>• {err}</div>
                  ))}
                </div>
              )}
            </Banner>
          )}

          {payloadEntries.length > 0 && (
            <div className={`p-3 ${sectionCardClassName()}`}>
              <div className="mb-2 font-semibold text-ink">
                Error Response Payloads (first per status)
              </div>
              <div className="flex flex-col gap-2">
                {payloadEntries.map(([code, body]) => (
                  <details key={code} open={payloadEntries.length <= 2}>
                    <summary className="cursor-pointer font-mono text-[11px] font-semibold text-danger-ink hover:underline">
                      HTTP {code}
                    </summary>
                    <pre className="mt-1 max-h-40 overflow-auto rounded bg-sunken p-2 font-mono text-[10.5px] whitespace-pre-wrap break-all text-ink">
                      {body}
                    </pre>
                  </details>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

import { useState } from 'react';

import type { LoadTestBucket } from '@/shared/types/domain';
import { sectionCardClassName } from '@/shared/ui/SectionCard';


const CHART_W = 560;
const CHART_H = 160;
const PAD_L = 44;
const PAD_R = 14;
const PAD_T = 14;
const PAD_B = 26;
const PLOT_W = CHART_W - PAD_L - PAD_R;
const PLOT_H = CHART_H - PAD_T - PAD_B;

function xPos(idx: number, len: number): number {
  if (len <= 1) return PAD_L + PLOT_W / 2;
  return PAD_L + (idx / (len - 1)) * PLOT_W;
}

function yPos(val: number, maxVal: number): number {
  const safeMax = maxVal > 0 ? maxVal : 1;
  return PAD_T + PLOT_H - Math.min(val / safeMax, 1) * PLOT_H;
}

function linePath(values: number[], maxVal: number): string {
  return values
    .map(
      (v, i) =>
        `${i === 0 ? 'M' : 'L'}${xPos(i, values.length).toFixed(1)},${yPos(v, maxVal).toFixed(1)}`,
    )
    .join(' ');
}

function areaPath(values: number[], maxVal: number): string {
  if (values.length === 0) return '';
  const line = linePath(values, maxVal);
  const lastX = xPos(values.length - 1, values.length).toFixed(1);
  const firstX = xPos(0, values.length).toFixed(1);
  const baseY = (PAD_T + PLOT_H).toFixed(1);
  return `${line} L${lastX},${baseY} L${firstX},${baseY} Z`;
}

function Grid({ maxVal, unit }: { maxVal: number; unit: string }) {
  const ticks = [0, 0.5, 1];
  return (
    <>
      {ticks.map((t) => {
        const y = PAD_T + PLOT_H * (1 - t);
        const label =
          maxVal * t >= 100
            ? `${String(Math.round(maxVal * t))}${unit}`
            : `${(maxVal * t).toFixed(maxVal * t === 0 ? 0 : 1)}${unit}`;
        return (
          <g key={t}>
            <line
              x1={PAD_L}
              y1={y}
              x2={PAD_L + PLOT_W}
              y2={y}
              stroke="var(--cl-line)"
              strokeDasharray={t === 0 ? undefined : '3 3'}
            />
            <text
              x={PAD_L - 6}
              y={y + 3.5}
              textAnchor="end"
              fill="var(--cl-muted)"
              fontSize="10"
              fontFamily="var(--font-mono)"
            >
              {label}
            </text>
          </g>
        );
      })}
    </>
  );
}

/** Dual-series live/final chart: RPS (area + line) and errors per bucket (bars). */
export function ThroughputChart({ timeline }: { timeline: LoadTestBucket[] }) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);
  const maxRps = Math.max(1, ...timeline.map((b) => b.rps));
  const maxErr = Math.max(1, ...timeline.map((b) => b.errors));
  const hovered = hoverIdx !== null ? timeline[hoverIdx] : undefined;

  return (
    <div className={`p-3 ${sectionCardClassName()}`}>
      <div className="mb-2 flex items-center justify-between gap-2 text-[11px]">
        <div className="font-semibold text-ink">Throughput & Errors</div>
        <div className="flex items-center gap-3 text-muted">
          <span className="inline-flex items-center gap-1">
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: 'var(--cl-accent)' }}
            />
            RPS
          </span>
          <span className="inline-flex items-center gap-1">
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: 'var(--cl-danger)' }}
            />
            Errors
          </span>
        </div>
      </div>

      {timeline.length === 0 ? (
        <div className="flex h-[160px] items-center justify-center text-muted">
          Waiting for samples…
        </div>
      ) : (
        <div className="relative">
          <svg
            viewBox={`0 0 ${String(CHART_W)} ${String(CHART_H)}`}
            className="h-[160px] w-full overflow-visible"
            onMouseLeave={() => {
              setHoverIdx(null);
            }}
          >
            <Grid maxVal={maxRps} unit="" />

            {timeline.map((b, i) => {
              if (b.errors <= 0) return null;
              const barH = (b.errors / maxErr) * PLOT_H * 0.45;
              const cx = xPos(i, timeline.length);
              return (
                <rect
                  key={`e-${String(i)}`}
                  x={cx - 3}
                  y={PAD_T + PLOT_H - barH}
                  width={6}
                  height={barH}
                  rx={1.5}
                  fill="var(--cl-danger)"
                  opacity={0.75}
                />
              );
            })}

            <path
              d={areaPath(
                timeline.map((b) => b.rps),
                maxRps,
              )}
              fill="var(--cl-accent)"
              opacity={0.14}
            />
            <path
              d={linePath(
                timeline.map((b) => b.rps),
                maxRps,
              )}
              fill="none"
              stroke="var(--cl-accent)"
              strokeWidth={2}
              strokeLinejoin="round"
            />

            {hovered && hoverIdx !== null && (
              <line
                x1={xPos(hoverIdx, timeline.length)}
                y1={PAD_T}
                x2={xPos(hoverIdx, timeline.length)}
                y2={PAD_T + PLOT_H}
                stroke="var(--cl-line-strong)"
                strokeDasharray="2 2"
              />
            )}

            {timeline.map((_, i) => {
              const sliceW = PLOT_W / Math.max(timeline.length, 1);
              return (
                <rect
                  key={`h-${String(i)}`}
                  x={xPos(i, timeline.length) - sliceW / 2}
                  y={PAD_T}
                  width={Math.max(sliceW, 4)}
                  height={PLOT_H}
                  fill="transparent"
                  onMouseEnter={() => {
                    setHoverIdx(i);
                  }}
                />
              );
            })}

            <text
              x={PAD_L}
              y={CHART_H - 6}
              fill="var(--cl-muted)"
              fontSize="10"
              fontFamily="var(--font-mono)"
            >
              0s
            </text>
            <text
              x={PAD_L + PLOT_W}
              y={CHART_H - 6}
              textAnchor="end"
              fill="var(--cl-muted)"
              fontSize="10"
              fontFamily="var(--font-mono)"
            >
              {((timeline[timeline.length - 1]?.offsetMs ?? 0) / 1000).toFixed(1)}
              s
            </text>
          </svg>

          {hovered && (
            <div className="mt-1 flex flex-wrap gap-3 font-mono text-[11px] text-muted">
              <span>{(hovered.offsetMs / 1000).toFixed(2)}s</span>
              <span className="text-ink">{hovered.rps.toFixed(1)} req/s</span>
              <span>{hovered.activeVUs} VUs</span>
              {hovered.errors > 0 && (
                <span className="text-danger-ink">
                  {hovered.errors} errors
                </span>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}

/** Dual-series latency chart showing p95 and average response time over the run. */
export function LatencyChart({ timeline }: { timeline: LoadTestBucket[] }) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);
  const maxMs = Math.max(1, ...timeline.map((b) => Math.max(b.p95Ms, b.avgMs)));
  const hovered = hoverIdx !== null ? timeline[hoverIdx] : undefined;

  return (
    <div className={`p-3 ${sectionCardClassName()}`}>
      <div className="mb-2 flex items-center justify-between gap-2 text-[11px]">
        <div className="font-semibold text-ink">Latency Over Time</div>
        <div className="flex items-center gap-3 text-muted">
          <span className="inline-flex items-center gap-1">
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: 'var(--cl-warn)' }}
            />
            p95
          </span>
          <span className="inline-flex items-center gap-1">
            <span
              className="h-2 w-2 rounded-full"
              style={{ background: 'var(--cl-ok)' }}
            />
            avg
          </span>
        </div>
      </div>

      {timeline.length === 0 ? (
        <div className="flex h-[160px] items-center justify-center text-muted">
          Waiting for samples…
        </div>
      ) : (
        <div>
          <svg
            viewBox={`0 0 ${String(CHART_W)} ${String(CHART_H)}`}
            className="h-[160px] w-full overflow-visible"
            onMouseLeave={() => {
              setHoverIdx(null);
            }}
          >
            <Grid maxVal={maxMs} unit="ms" />

            <path
              d={linePath(
                timeline.map((b) => b.p95Ms),
                maxMs,
              )}
              fill="none"
              stroke="var(--cl-warn)"
              strokeWidth={2}
              strokeLinejoin="round"
            />
            <path
              d={linePath(
                timeline.map((b) => b.avgMs),
                maxMs,
              )}
              fill="none"
              stroke="var(--cl-ok)"
              strokeWidth={1.75}
              strokeLinejoin="round"
            />

            {hovered && hoverIdx !== null && (
              <line
                x1={xPos(hoverIdx, timeline.length)}
                y1={PAD_T}
                x2={xPos(hoverIdx, timeline.length)}
                y2={PAD_T + PLOT_H}
                stroke="var(--cl-line-strong)"
                strokeDasharray="2 2"
              />
            )}

            {timeline.map((_, i) => {
              const sliceW = PLOT_W / Math.max(timeline.length, 1);
              return (
                <rect
                  key={`lh-${String(i)}`}
                  x={xPos(i, timeline.length) - sliceW / 2}
                  y={PAD_T}
                  width={Math.max(sliceW, 4)}
                  height={PLOT_H}
                  fill="transparent"
                  onMouseEnter={() => {
                    setHoverIdx(i);
                  }}
                />
              );
            })}

            <text
              x={PAD_L}
              y={CHART_H - 6}
              fill="var(--cl-muted)"
              fontSize="10"
              fontFamily="var(--font-mono)"
            >
              0s
            </text>
            <text
              x={PAD_L + PLOT_W}
              y={CHART_H - 6}
              textAnchor="end"
              fill="var(--cl-muted)"
              fontSize="10"
              fontFamily="var(--font-mono)"
            >
              {((timeline[timeline.length - 1]?.offsetMs ?? 0) / 1000).toFixed(1)}
              s
            </text>
          </svg>

          {hovered && (
            <div className="mt-1 flex flex-wrap gap-3 font-mono text-[11px] text-muted">
              <span>{(hovered.offsetMs / 1000).toFixed(2)}s</span>
              <span className="text-ok-ink">
                avg {hovered.avgMs.toFixed(1)} ms
              </span>
              <span className="text-warn-ink">
                p95 {hovered.p95Ms.toFixed(1)} ms
              </span>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

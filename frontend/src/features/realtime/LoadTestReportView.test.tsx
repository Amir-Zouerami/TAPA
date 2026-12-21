import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import type { LoadTestReport } from '@/shared/types/domain';

import { LoadTestReportView } from './LoadTestReportView';

function makeReport(over: Partial<LoadTestReport> = {}): LoadTestReport {
  return {
    totalRequests: 120,
    successCount: 118,
    errorCount: 2,
    errorRatePct: 1.67,
    elapsedMs: 2000,
    rps: 60,
    totalBytes: 12288,
    bytesPerSec: 6144,
    minMs: 5,
    avgMs: 22.5,
    p50Ms: 20,
    p90Ms: 40,
    p95Ms: 55,
    p99Ms: 90,
    p999Ms: 120,
    maxMs: 130,
    statusCounts: { '200': 118, '503': 2 },
    errorCounts: { 'HTTP 503': 2 },
    errorPayloads: { '503': '{"error":"service unavailable"}' },
    sampleErrors: [],
    timeline: [
      {
        offsetMs: 250,
        activeVUs: 5,
        requests: 15,
        errors: 0,
        rps: 60,
        avgMs: 20,
        p95Ms: 50,
        bytes: 1500,
      },
      {
        offsetMs: 500,
        activeVUs: 10,
        requests: 16,
        errors: 2,
        rps: 64,
        avgMs: 25,
        p95Ms: 60,
        bytes: 1600,
      },
    ],
    histogram: [
      { label: '0–10ms', minMs: 0, maxMs: 10, count: 20 },
      { label: '10–25ms', minMs: 10, maxMs: 25, count: 60 },
      { label: '25–50ms', minMs: 25, maxMs: 50, count: 40 },
    ],
    thresholds: [
      { metric: 'Error rate', target: '≤ 1.00%', actual: '1.67%', passed: false },
      { metric: 'p95 latency', target: '≤ 100.0 ms', actual: '55.0 ms', passed: true },
    ],
    activeVUs: 0,
    warmupActive: false,
    done: true,
    progressPct: 100,
    ...over,
  };
}

describe('LoadTestReportView', () => {
  it('renders KPIs, charts, SLA thresholds, histogram, status bars, errors, and baseline deltas', () => {
    render(
      <LoadTestReportView
        report={makeReport()}
        baseline={makeReport({ rps: 50, p95Ms: 70, errorRatePct: 0.5 })}
        running={false}
        transport={null}
        notify={() => undefined}
      />,
    );

    expect(screen.getByText('60.0 req/s')).toBeTruthy();
    expect(screen.getByText('+10.0 req/s vs baseline')).toBeTruthy();
    expect(screen.getByText('Throughput & Errors')).toBeTruthy();
    expect(screen.getByText('Latency Over Time')).toBeTruthy();
    expect(screen.getByText('Latency Distribution')).toBeTruthy();
    expect(screen.getByText(/Error rate: 1.67%/)).toBeTruthy();
    expect(screen.getByText(/p95 latency: 55.0 ms/)).toBeTruthy();
    expect(screen.getByText('HTTP 503:')).toBeTruthy();
    expect(screen.getByText('{"error":"service unavailable"}')).toBeTruthy();
  });

  it('shows live progress bar while running', () => {
    render(
      <LoadTestReportView
        report={makeReport({ done: false, activeVUs: 7, progressPct: 42 })}
        running
        transport={null}
        notify={() => undefined}
      />,
    );

    expect(screen.getByText('Running load test')).toBeTruthy();
    expect(screen.getByText('7 active VUs')).toBeTruthy();
    expect(screen.getByText(/42%/)).toBeTruthy();
  });
});

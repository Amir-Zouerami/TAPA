import type {
  StreamSession,
  GRPCMethodInfo,
  LoadTestReport,
  GRPCInvokeResult,
  MockServerStatus,
  CaptureProxyStatus,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

import { arr, mapKeyValue } from './common';
import {
  protocolFromWails,
  directionFromWails,
  httpMethodFromWails,
} from './enums';

export function mapStreamSession(s: DomainModels.StreamSession): StreamSession {
  return {
    id: s.id,
    protocol: protocolFromWails(s.protocol),
    url: s.url,
    connected: s.connected,
    eventCount: s.eventCount,
    startedAt: s.startedAt,
    error: s.error,
    events: arr(s.events).map((ev) => ({
      id: ev.id,
      sessionId: ev.sessionId,
      protocol: protocolFromWails(ev.protocol),
      direction: directionFromWails(ev.direction),
      eventType: ev.eventType,
      data: ev.data,
      timestamp: ev.timestamp,
    })),
  };
}

export function mapMockStatus(
  m: DomainModels.MockServerStatus,
): MockServerStatus {
  return {
    running: m.running,
    port: m.port,
    baseUrl: m.baseUrl,
    routeCount: m.routeCount,
    logs: arr(m.logs).map((l) => ({
      id: l.id,
      method: l.method,
      path: l.path,
      statusCode: l.statusCode,
      matchedExampleId: l.matchedExampleId,
      timestamp: l.timestamp,
    })),
  };
}

export function mapCaptureProxyStatus(
  st: DomainModels.CaptureProxyStatus,
): CaptureProxyStatus {
  return {
    running: st.running,
    port: st.port,
    baseUrl: st.baseUrl,
    entries: arr(st.entries).map((e) => ({
      id: e.id,
      method: httpMethodFromWails(e.method),
      url: e.url,
      headers: arr(e.headers).map(mapKeyValue),
      body: e.body,
      statusCode: e.statusCode,
      durationMs: e.durationMs,
      sizeBytes: e.sizeBytes,
      capturedAt: e.capturedAt,
    })),
  };
}

export function mapGrpcMethod(m: DomainModels.GRPCMethodInfo): GRPCMethodInfo {
  return {
    service: m.service,
    method: m.method,
    fullMethod: m.fullMethod,
    sampleInputJson: m.sampleInputJson,
    clientStreaming: m.clientStreaming,
    serverStreaming: m.serverStreaming,
  };
}

export function mapGrpcResult(
  res: DomainModels.GRPCInvokeResult,
): GRPCInvokeResult {
  return {
    statusCode: res.statusCode,
    responseJson: res.responseJson,
    responseHeaders: arr(res.responseHeaders).map(mapKeyValue),
    durationMs: res.durationMs,
    error: res.error,
  };
}

export function mapLoadTestReport(
  r: DomainModels.LoadTestReport,
): LoadTestReport {
  return {
    totalRequests: r.totalRequests,
    successCount: r.successCount,
    errorCount: r.errorCount,
    errorRatePct: r.errorRatePct,
    elapsedMs: r.elapsedMs,
    rps: r.rps,
    totalBytes: r.totalBytes,
    bytesPerSec: r.bytesPerSec,
    minMs: r.minMs,
    avgMs: r.avgMs,
    p50Ms: r.p50Ms,
    p90Ms: r.p90Ms,
    p95Ms: r.p95Ms,
    p99Ms: r.p99Ms,
    p999Ms: r.p999Ms,
    maxMs: r.maxMs,
    statusCounts: Object.fromEntries(
      Object.entries(r.statusCounts).filter(
        (entry): entry is [string, number] => typeof entry[1] === 'number',
      ),
    ),
    errorCounts: Object.fromEntries(
      Object.entries(r.errorCounts).filter(
        (entry): entry is [string, number] => typeof entry[1] === 'number',
      ),
    ),
    errorPayloads: Object.fromEntries(
      Object.entries(r.errorPayloads).filter(
        (entry): entry is [string, string] => typeof entry[1] === 'string',
      ),
    ),
    sampleErrors: arr(r.sampleErrors),
    timeline: arr(r.timeline).map((b) => ({
      offsetMs: b.offsetMs,
      activeVUs: b.activeVUs,
      requests: b.requests,
      errors: b.errors,
      rps: b.rps,
      avgMs: b.avgMs,
      p95Ms: b.p95Ms,
      bytes: b.bytes,
    })),
    histogram: arr(r.histogram).map((h) => ({
      label: h.label,
      minMs: h.minMs,
      maxMs: h.maxMs,
      count: h.count,
    })),
    thresholds: arr(r.thresholds).map((t) => ({
      metric: t.metric,
      target: t.target,
      actual: t.actual,
      passed: t.passed,
    })),
    activeVUs: r.activeVUs,
    warmupActive: Boolean(r.warmupActive),
    done: r.done,
    progressPct: r.progressPct,
  };
}

import type { KeyValue, HTTPMethod, HttpRequest } from './domainRequest';

export interface SchematicaInstance {
  id: string;
  name: string;
  baseUrl: string;
  authType: string;
  healthy: boolean;
  /** Why the last check failed: unreachable, not a Schematica server, token refused. */
  healthError?: string;
  lastSyncedAt: string;
  updatedAt: string;
}

export interface SchematicaProject {
  id: string;
  name: string;
  description?: string;
  specUrl: string;
  endpointCount: number;
}

export interface ContractDiffEntry {
  kind: string;
  method: string;
  path: string;
  summary: string;
}

export type RealtimeProtocol = 'websocket' | 'sse' | 'mqtt' | 'socketio';
export type StreamDirection = 'incoming' | 'outgoing' | 'system';

export interface StreamEvent {
  id: string;
  sessionId: string;
  protocol: RealtimeProtocol;
  direction: StreamDirection;
  eventType?: string;
  data: string;
  timestamp: string;
}

export interface StreamSession {
  id: string;
  protocol: RealtimeProtocol;
  url: string;
  connected: boolean;
  eventCount: number;
  startedAt: string;
  error?: string;
  events: StreamEvent[];
}

export interface MockRouteLog {
  id: string;
  method: string;
  path: string;
  statusCode: number;
  matchedExampleId?: string;
  timestamp: string;
}

export interface MockServerStatus {
  running: boolean;
  port: number;
  baseUrl: string;
  routeCount: number;
  logs: MockRouteLog[];
}

export interface GRPCMethodInfo {
  service: string;
  method: string;
  fullMethod: string;
  sampleInputJson: string;
  clientStreaming: boolean;
  serverStreaming: boolean;
}

export interface GRPCInvokeRequest {
  target: string;
  protoContent?: string;
  serviceMethod: string;
  requestJson: string;
  metadata: KeyValue[];
  useTls: boolean;
  insecureTls: boolean;
  timeoutMs: number;
}

export interface GRPCInvokeResult {
  statusCode: string;
  responseJson: string;
  responseHeaders: KeyValue[];
  durationMs: number;
  error?: string;
}

export interface SyncConflict {
  entityType: string;
  entityId: string;
  name: string;
  localSummary: string;
  remoteSummary: string;
  diffText: string;
}

export interface SchematicaNote {
  id: string;
  author: string;
  body: string;
  createdAt: string;
}

export interface LoadTestThresholds {
  maxErrorRatePct?: number;
  maxP95Ms?: number;
  maxP99Ms?: number;
  minRps?: number;
}

export interface LoadTestThresholdResult {
  metric: string;
  target: string;
  actual: string;
  passed: boolean;
}

export interface LoadTestBucket {
  offsetMs: number;
  activeVUs: number;
  requests: number;
  errors: number;
  rps: number;
  avgMs: number;
  p95Ms: number;
  bytes: number;
}

export interface LoadTestHistogramBucket {
  label: string;
  minMs: number;
  maxMs: number;
  count: number;
}

export interface LoadTestConfig {
  request: HttpRequest;
  activeEnvId: string;
  virtualUsers: number;
  durationSec: number;
  iterations: number;
  rampUpSec?: number;
  warmupSec?: number;
  thinkTimeMs?: number;
  thinkTimeJitterMs?: number;
  maxRps?: number;
  thresholds?: LoadTestThresholds;
}

export interface LoadTestReport {
  totalRequests: number;
  successCount: number;
  errorCount: number;
  errorRatePct: number;
  elapsedMs: number;
  rps: number;
  totalBytes: number;
  bytesPerSec: number;
  minMs: number;
  avgMs: number;
  p50Ms: number;
  p90Ms: number;
  p95Ms: number;
  p99Ms: number;
  p999Ms: number;
  maxMs: number;
  statusCounts: Record<string, number>;
  errorCounts: Record<string, number>;
  errorPayloads: Record<string, string>;
  sampleErrors: string[];
  timeline: LoadTestBucket[];
  histogram: LoadTestHistogramBucket[];
  thresholds: LoadTestThresholdResult[];
  activeVUs: number;
  warmupActive: boolean;
  done: boolean;
  progressPct: number;
}

export interface LoadTestProgressEvent {
  executionId: string;
  report: LoadTestReport;
}

export interface SavedLoadTestReport {
  id: string;
  name: string;
  requestId?: string;
  requestName?: string;
  method?: HTTPMethod;
  url?: string;
  config: LoadTestConfig;
  report: LoadTestReport;
  createdAt: string;
}

export interface CapturedTrafficEntry {
  id: string;
  method: HTTPMethod;
  url: string;
  headers: KeyValue[];
  body: string;
  statusCode: number;
  durationMs: number;
  sizeBytes: number;
  capturedAt: string;
}

export interface CaptureProxyStatus {
  running: boolean;
  port: number;
  baseUrl: string;
  entries: CapturedTrafficEntry[];
}

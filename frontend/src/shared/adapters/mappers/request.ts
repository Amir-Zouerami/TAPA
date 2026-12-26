import type {
  HttpRequest,
  HistoryEntry,
  MultipartField,
  ExecutionResult,
  ResolvedVariable,
  CollectionRunReport,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

import {
  arr,
  mapAuth,
  toWailsAuth,
  mapKeyValue,
  stringRecord,
  toWailsKeyValue,
} from './common';
import {
  httpMethodFromWails,
  bodyFormatFromWails,
  BODY_FORMAT_TO_WAILS,
  HTTP_METHOD_TO_WAILS,
} from './enums';

function mapMultipartField(f: DomainModels.MultipartField): MultipartField {
  return {
    id: f.id,
    key: f.key,
    value: f.value,
    fieldType: f.fieldType === 'file' ? 'file' : 'text',
    filePath: f.filePath,
    contentType: f.contentType,
    enabled: f.enabled,
  };
}

function toWailsMultipartField(f: MultipartField): DomainModels.MultipartField {
  return new DomainModels.MultipartField({
    id: f.id,
    key: f.key,
    value: f.value,
    fieldType: f.fieldType,
    filePath: f.filePath,
    contentType: f.contentType,
    enabled: f.enabled,
  });
}

export function mapRequest(r: DomainModels.Request): HttpRequest {
  return {
    id: r.id,
    collectionId: r.collectionId,
    folderId: r.folderId,
    name: r.name,
    description: r.description,
    method: httpMethodFromWails(r.method),
    url: r.url,
    queryParams: arr(r.queryParams).map(mapKeyValue),
    pathParams: arr(r.pathParams).map(mapKeyValue),
    headers: arr(r.headers).map(mapKeyValue),
    cookies: arr(r.cookies).map(mapKeyValue),
    auth: mapAuth(r.auth),
    bodyFormat: bodyFormatFromWails(r.bodyFormat),
    body: r.body,
    graphQL: {
      query: r.graphQL.query,
      variables: r.graphQL.variables,
    },
    formData: arr(r.formData).map(mapMultipartField),
    binaryFilePath: r.binaryFilePath,
    timeoutMs: r.timeoutMs,
    followRedirects: r.followRedirects,
    maxRedirects: r.maxRedirects,
    stripReferer: r.stripReferer,
    verifySsl: r.verifySsl,
    caCertPath: r.caCertPath,
    clientCertPath: r.clientCertPath,
    clientKeyPath: r.clientKeyPath,
    proxyUrl: r.proxyUrl,
    autoEncodeUrl: r.autoEncodeUrl,
    preferHttp3: r.preferHttp3,
    preRequestScript: r.preRequestScript,
    testScript: r.testScript,
    position: r.position,
    lifecycleStatus: r.lifecycleStatus,
    schematicaEndpointId: r.schematicaEndpointId,
    responseSchema: r.responseSchema,
    updatedAt: r.updatedAt,
  };
}

/**
 * `updatedAt` is intentionally not sent: the backend owns it and stamps it on
 * every save.
 */
export function toWailsRequest(r: HttpRequest): DomainModels.Request {
  return new DomainModels.Request({
    id: r.id,
    collectionId: r.collectionId,
    folderId: r.folderId,
    name: r.name,
    description: r.description,
    method: HTTP_METHOD_TO_WAILS[r.method],
    url: r.url,
    queryParams: r.queryParams.map(toWailsKeyValue),
    pathParams: r.pathParams.map(toWailsKeyValue),
    headers: r.headers.map(toWailsKeyValue),
    cookies: r.cookies.map(toWailsKeyValue),
    auth: toWailsAuth(r.auth),
    bodyFormat: BODY_FORMAT_TO_WAILS[r.bodyFormat],
    body: r.body,
    graphQL: new DomainModels.GraphQLBody({
      query: r.graphQL.query,
      variables: r.graphQL.variables,
    }),
    formData: r.formData.map(toWailsMultipartField),
    binaryFilePath: r.binaryFilePath,
    timeoutMs: r.timeoutMs,
    followRedirects: r.followRedirects,
    maxRedirects: r.maxRedirects,
    stripReferer: r.stripReferer,
    verifySsl: r.verifySsl,
    caCertPath: r.caCertPath,
    clientCertPath: r.clientCertPath,
    clientKeyPath: r.clientKeyPath,
    proxyUrl: r.proxyUrl,
    autoEncodeUrl: r.autoEncodeUrl,
    preferHttp3: r.preferHttp3,
    preRequestScript: r.preRequestScript,
    testScript: r.testScript,
    position: r.position,
    lifecycleStatus: r.lifecycleStatus,
    schematicaEndpointId: r.schematicaEndpointId,
    responseSchema: r.responseSchema,
  });
}

export function mapHistoryEntry(h: DomainModels.HistoryEntry): HistoryEntry {
  return {
    id: h.id,
    requestId: h.requestId,
    method: httpMethodFromWails(h.method),
    url: h.url,
    resolvedUrl: h.resolvedUrl,
    statusCode: h.statusCode,
    responseStatusText: h.responseStatusText,
    durationMs: h.durationMs,
    sizeBytes: h.sizeBytes,
    pinned: h.pinned,
    requestSnapshot: h.requestSnapshot,
    response: h.response ? mapExecutionResult(h.response) : undefined,
    executedAt: h.executedAt,
  };
}

export function mapExecutionResult(
  res: DomainModels.ExecutionResult,
): ExecutionResult {
  return {
    statusCode: res.statusCode,
    statusText: res.statusText,
    protocol: res.protocol,
    contentType: res.contentType,
    headers: arr(res.headers).map(mapKeyValue),
    cookies: arr(res.cookies).map(mapKeyValue),
    body: res.body,
    bodyTruncated: res.bodyTruncated,
    sizeBytes: res.sizeBytes,
    isBinary: res.isBinary,
    bodyHexPreview: res.bodyHexPreview,

    timing: {
      dnsLookupMs: res.timing.dnsLookupMs,
      tcpConnectMs: res.timing.tcpConnectMs,
      tlsHandshakeMs: res.timing.tlsHandshakeMs,
      ttfbMs: res.timing.ttfbMs,
      downloadMs: res.timing.downloadMs,
      totalMs: res.timing.totalMs,
      connectionReused: res.timing.connectionReused,
    },

    redirectHops: arr(res.redirectHops).map((h) => ({
      url: h.url,
      statusCode: h.statusCode,
      durationMs: h.durationMs,
    })),

    wireAudit: {
      method: res.wireAudit.method,
      url: res.wireAudit.url,
      headers: arr(res.wireAudit.headers).map(mapKeyValue),
      bodyPreview: res.wireAudit.bodyPreview,
    },

    proxyUsed: res.proxyUsed,

    scriptOutput: {
      consoleLogs: arr(res.scriptOutput.consoleLogs),
      assertions: arr(res.scriptOutput.assertions).map((a) => ({
        name: a.name,
        passed: a.passed,
        error: a.error,
        expected: a.expected,
        actual: a.actual,
        diff: a.diff,
      })),
      envUpdates: res.scriptOutput.envUpdates
        ? stringRecord(res.scriptOutput.envUpdates)
        : undefined,
      scriptError: res.scriptOutput.scriptError,
    },

    executedAt: res.executedAt,
  };
}

export function mapCollectionRunReport(
  r: DomainModels.CollectionRunReport,
): CollectionRunReport {
  return {
    collectionId: r.collectionId,
    collectionName: r.collectionName,
    environmentId: r.environmentId,
    startedAt: r.startedAt,
    durationMs: r.durationMs,
    iterations: r.iterations,
    cancelled: r.cancelled,
    totalRequests: r.totalRequests,
    passedAssertions: r.passedAssertions,
    failedAssertions: r.failedAssertions,
    items: arr(r.items).map((it) => ({
      iteration: it.iteration,
      requestId: it.requestId,
      requestName: it.requestName,
      method: httpMethodFromWails(it.method),
      url: it.url,
      statusCode: it.statusCode,
      durationMs: it.durationMs,
      passedAssertions: it.passedAssertions,
      failedAssertions: it.failedAssertions,
      assertions: arr(it.assertions).map((a) => ({
        name: a.name,
        passed: a.passed,
        error: a.error,
        expected: a.expected,
        actual: a.actual,
        diff: a.diff,
      })),
      error: it.error,
    })),
  };
}

export function mapResolvedVariable(
  v: DomainModels.ResolvedVariable,
): ResolvedVariable {
  return {
    name: v.name,
    value: v.value,
    scope: v.scope,
    found: v.found,
    isSecret: v.isSecret ?? false,
  };
}

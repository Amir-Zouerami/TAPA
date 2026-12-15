import type { WorkspaceTransport } from '@/shared/ports/transport';

import { toWailsRequest } from '../mappers/request';
import { arr, toWailsKeyValue } from '../mappers/common';
import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';
import * as StreamService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/streamservice';
import * as ExecutionService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/executionservice';
import {
  mapMockStatus,
  mapGrpcMethod,
  mapGrpcResult,
  mapStreamSession,
  mapLoadTestReport,
  mapCaptureProxyStatus,
} from '../mappers/realtime';

/**
 * Long-lived and diagnostic protocols: WebSocket, SSE, Socket.IO, MQTT, gRPC,
 * the mock server, the capture proxy and load testing.
 */
function toWailsLoadTestConfig(
  cfg: import('@/shared/types/domain').LoadTestConfig,
): DomainModels.LoadTestConfig {
  const thresholds = cfg.thresholds
    ? new DomainModels.LoadTestThresholds({
        maxErrorRatePct: cfg.thresholds.maxErrorRatePct ?? null,
        maxP95Ms: cfg.thresholds.maxP95Ms ?? null,
        maxP99Ms: cfg.thresholds.maxP99Ms ?? null,
        minRps: cfg.thresholds.minRps ?? null,
      })
    : null;

  return new DomainModels.LoadTestConfig({
    request: toWailsRequest(cfg.request),
    activeEnvId: cfg.activeEnvId,
    virtualUsers: cfg.virtualUsers,
    durationSec: cfg.durationSec,
    iterations: cfg.iterations,
    rampUpSec: cfg.rampUpSec ?? 0,
    warmupSec: cfg.warmupSec ?? 0,
    thinkTimeMs: cfg.thinkTimeMs ?? 0,
    thinkTimeJitterMs: cfg.thinkTimeJitterMs ?? 0,
    maxRps: cfg.maxRps ?? 0,
    thresholds,
  });
}

const WAILS_METHODS: Record<string, DomainModels.HTTPMethod> = {
  GET: DomainModels.HTTPMethod.MethodGET,
  QUERY: DomainModels.HTTPMethod.MethodQUERY,
  POST: DomainModels.HTTPMethod.MethodPOST,
  PUT: DomainModels.HTTPMethod.MethodPUT,
  PATCH: DomainModels.HTTPMethod.MethodPATCH,
  DELETE: DomainModels.HTTPMethod.MethodDELETE,
  OPTIONS: DomainModels.HTTPMethod.MethodOPTIONS,
  HEAD: DomainModels.HTTPMethod.MethodHEAD,
};

function toWailsMethod(method?: string): DomainModels.HTTPMethod {
  return (method && WAILS_METHODS[method]) || DomainModels.HTTPMethod.MethodGET;
}

export const realtimeTransport: Pick<
  WorkspaceTransport,
  | 'connectSocketIo'
  | 'emitSocketIo'
  | 'connectWebSocket'
  | 'sendWebSocket'
  | 'connectSse'
  | 'getStreamSession'
  | 'getStreamUpdates'
  | 'disconnectStream'
  | 'connectMqtt'
  | 'subscribeMqtt'
  | 'publishMqtt'
  | 'startMockServer'
  | 'stopMockServer'
  | 'getMockServerStatus'
  | 'discoverGrpcServices'
  | 'invokeGrpcUnary'
  | 'runLoadTest'
  | 'listLoadTestReports'
  | 'saveLoadTestReport'
  | 'deleteLoadTestReport'
  | 'startCaptureProxy'
  | 'stopCaptureProxy'
  | 'getCaptureProxyStatus'
  | 'clearCaptureProxy'
> = {
  async connectSocketIo(
    url,
    namespace,
    authJson,
    headers,
    insecureTls = false,
  ) {
    return mapStreamSession(
      await StreamService.ConnectSocketIO(
        url,
        namespace,
        authJson,
        headers,
        insecureTls,
      ),
    );
  },

  async emitSocketIo(sessionId, event, payload) {
    return mapStreamSession(
      await StreamService.EmitSocketIO(sessionId, event, payload),
    );
  },

  async connectWebSocket(url, headers, insecureTls = false) {
    return mapStreamSession(
      await StreamService.ConnectWebSocket(url, headers, insecureTls),
    );
  },

  async sendWebSocket(sessionId, payload) {
    return mapStreamSession(await StreamService.SendWebSocket(sessionId, payload));
  },

  async connectSse(url, headers, insecureTls = false) {
    return mapStreamSession(
      await StreamService.ConnectSSE(url, headers, insecureTls),
    );
  },

  async getStreamSession(sessionId) {
    return mapStreamSession(await StreamService.GetStreamSession(sessionId));
  },

  async getStreamUpdates(sessionId, sinceCount) {
    return mapStreamSession(
      await StreamService.GetStreamSessionSince(sessionId, sinceCount),
    );
  },

  async disconnectStream(sessionId) {
    return mapStreamSession(await StreamService.DisconnectStream(sessionId));
  },

  async connectMqtt(
    brokerUrl,
    clientId,
    username,
    password,
    insecureTls = false,
  ) {
    return mapStreamSession(
      await StreamService.ConnectMQTT(
        brokerUrl,
        clientId,
        username,
        password,
        insecureTls,
      ),
    );
  },

  async subscribeMqtt(sessionId, topic, qos) {
    return mapStreamSession(
      await StreamService.SubscribeMQTT(sessionId, topic, qos),
    );
  },

  async publishMqtt(sessionId, topic, payload, qos, retain) {
    return mapStreamSession(
      await StreamService.PublishMQTT(sessionId, topic, payload, qos, retain),
    );
  },

  async startMockServer(port) {
    return mapMockStatus(await StreamService.StartMockServer(port));
  },

  async stopMockServer() {
    return mapMockStatus(await StreamService.StopMockServer());
  },

  async getMockServerStatus() {
    return mapMockStatus(await StreamService.GetMockServerStatus());
  },

  async discoverGrpcServices(target, protoContent, useTls, insecureTls) {
    const list = await StreamService.DiscoverGRPCServices(
      target,
      protoContent,
      useTls,
      insecureTls,
    );

    return arr(list).map(mapGrpcMethod);
  },

  async invokeGrpcUnary(req) {
    const res = await StreamService.InvokeGRPCUnary(
      new DomainModels.GRPCInvokeRequest({
        target: req.target,
        protoContent: req.protoContent,
        serviceMethod: req.serviceMethod,
        requestJson: req.requestJson,
        metadata: req.metadata.map(toWailsKeyValue),
        useTls: req.useTls,
        insecureTls: req.insecureTls,
        timeoutMs: req.timeoutMs,
      }),
    );

    return mapGrpcResult(res);
  },

  async runLoadTest(cfg, executionId) {
    const report = await ExecutionService.RunLoadTest(
      toWailsLoadTestConfig(cfg),
      executionId,
    );

    return mapLoadTestReport(report);
  },

  async listLoadTestReports() {
    const items = await ExecutionService.ListLoadTestReports();
    return items.map((item) => ({
      id: item.id,
      name: item.name,
      requestId: item.requestId,
      requestName: item.requestName,
      method: item.method as import('@/shared/types/domain').HTTPMethod,
      url: item.url,
      config: item.config as unknown as import('@/shared/types/domain').LoadTestConfig,
      report: mapLoadTestReport(item.report),
      createdAt: item.createdAt,
    }));
  },

  async saveLoadTestReport(saved) {
    const res = await ExecutionService.SaveLoadTestReport(
      new DomainModels.SavedLoadTestReport({
        id: saved.id,
        name: saved.name,
        requestId: saved.requestId ?? '',
        requestName: saved.requestName ?? '',
        method: toWailsMethod(saved.method),
        url: saved.url ?? '',
        config: toWailsLoadTestConfig(saved.config),
        report: new DomainModels.LoadTestReport({
          ...saved.report,
          errorPayloads: saved.report.errorPayloads,
        }),
        createdAt: saved.createdAt,
      }),
    );
    return {
      id: res.id,
      name: res.name,
      requestId: res.requestId,
      requestName: res.requestName,
      method: res.method as import('@/shared/types/domain').HTTPMethod,
      url: res.url,
      config: res.config as unknown as import('@/shared/types/domain').LoadTestConfig,
      report: mapLoadTestReport(res.report),
      createdAt: res.createdAt,
    };
  },

  async deleteLoadTestReport(id) {
    await ExecutionService.DeleteLoadTestReport(id);
  },

  async startCaptureProxy(port) {
    return mapCaptureProxyStatus(await StreamService.StartCaptureProxy(port));
  },

  async stopCaptureProxy() {
    return mapCaptureProxyStatus(await StreamService.StopCaptureProxy());
  },

  async getCaptureProxyStatus() {
    return mapCaptureProxyStatus(await StreamService.GetCaptureProxyStatus());
  },

  async clearCaptureProxy() {
    return mapCaptureProxyStatus(await StreamService.ClearCaptureProxy());
  },
};

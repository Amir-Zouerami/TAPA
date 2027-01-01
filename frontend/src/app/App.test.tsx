import { it, vi, expect, describe } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';

import type { WorkspaceTransport } from '@/shared/ports/transport';
import type {
  Folder,
  Collection,
  Environment,
  HttpRequest,
  HistoryEntry,
  UserSettings,
  RequestExample,
  ExecutionResult,
  WorkspaceSnapshot,
  SchematicaInstance,
  CollectionRunReport,
} from '@/shared/types/domain';

import { App } from './App';

vi.mock('@/shared/ui/CodeEditor', () => ({
  CodeEditor: ({ value }: { value: string }) => (
    <textarea readOnly value={value} data-testid="mock-code-editor" />
  ),
}));

const sampleRequest: HttpRequest = {
  id: 'req-1',
  collectionId: 'col-1',
  name: 'Echo GET Request',
  method: 'GET',
  url: 'https://httpbin.org/get',
  queryParams: [],
  pathParams: [],
  headers: [],
  cookies: [],
  auth: { type: 'none' },
  bodyFormat: 'none',
  body: '',
  graphQL: { query: '', variables: '{}' },
  formData: [],
  timeoutMs: 30000,
  followRedirects: true,
  maxRedirects: 10,
  stripReferer: false,
  verifySsl: true,
  autoEncodeUrl: true,
  position: 0,
  updatedAt: '2026-12-14T00:00:00Z',
};

const sampleSettings: UserSettings = {
  theme: 'dark',
  editorThemeLight: 'lantern-light',
  editorThemeDark: 'lantern-dark',
  uiFontSize: 14,
  editorFontSize: 13,
  maxHistory: 300,
  defaultTimeoutMs: 30000,
  verifySslDefault: true,
  followRedirects: true,
  maxRedirects: 10,
  checkForUpdates: true,
  storageBackend: 'sqlite',
  keybindings: [],
};

const sampleCollection: Collection = {
  id: 'col-1',
  name: 'Starter Workspace',
  sharedAuth: { type: 'none' },
  sharedHeaders: [],
  variables: [],
  position: 0,
  updatedAt: '2026-12-14T00:00:00Z',
};

const sampleEnv: Environment = {
  id: 'env-1',
  name: 'Local',
  variables: [],
  updatedAt: '2026-12-14T00:00:00Z',
};

const sampleSnapshot: WorkspaceSnapshot = {
  storageBackend: 'sqlite',
  collections: [sampleCollection],
  folders: [],
  requests: [sampleRequest],
  examples: [],
  environments: [sampleEnv],
  history: [],
  settings: sampleSettings,
  schematicaInstances: [],
};

function createMockTransport(): WorkspaceTransport {
  return {
    getWorkspaceSnapshot: () => Promise.resolve(sampleSnapshot),
    executeRequest: () => Promise.resolve({} as ExecutionResult),
    cancelExecution: () => Promise.resolve(true),
    runCollection: () => Promise.resolve({} as CollectionRunReport),
    inspectTemplateVariables: () => Promise.resolve([]),
    filterResponseJson: (raw: string) => Promise.resolve(raw),
    getHistoryEntry: () => Promise.reject(new Error('not found')),
    filterResponseJsonByExecution: () => Promise.resolve('{}'),
    prettyFormatJson: (raw: string) => Promise.resolve(raw),
    generateCode: () => Promise.resolve('curl https://httpbin.org/get'),
    saveCollection: (c: Collection) => Promise.resolve(c),
    deleteCollection: () => Promise.resolve(),
    saveFolder: (f: Folder) => Promise.resolve(f),
    deleteFolder: () => Promise.resolve(),
    saveRequest: (r: HttpRequest) => Promise.resolve(r),
    deleteRequest: () => Promise.resolve(),
    saveResponseToFile: () => Promise.resolve(''),
    saveTextFile: () => Promise.resolve(''),
    listWorkspaces: () =>
      Promise.resolve({
        activeId: 'default',
        profiles: [
          {
            id: 'default',
            name: 'Default Workspace',
            color: '',
            createdAt: '',
          },
        ],
      }),
    createWorkspace: (name, color) =>
      Promise.resolve({
        id: 'ws-test',
        name,
        color,
        createdAt: '',
      }),
    updateWorkspace: (id, name, color) =>
      Promise.resolve({
        id,
        name,
        color,
        createdAt: '',
      }),
    switchWorkspace: () => Promise.resolve(sampleSnapshot),
    deleteWorkspace: () => Promise.resolve(),
    duplicateRequest: () => Promise.reject(new Error('not used')),
    duplicateFolder: () => Promise.reject(new Error('not used')),
    duplicateCollection: () => Promise.reject(new Error('not used')),
    saveExample: (ex: RequestExample) => Promise.resolve(ex),
    deleteExample: () => Promise.resolve(),
    saveEnvironment: (e: Environment) => Promise.resolve(e),
    deleteEnvironment: () => Promise.resolve(),
    importDotEnv: () => Promise.resolve(sampleEnv),
    exportDotEnv: () => Promise.resolve(''),
    revealEnvironmentSecret: () => Promise.resolve('top-secret'),
    listHistory: () => Promise.resolve([] as HistoryEntry[]),
    toggleHistoryPin: () => Promise.resolve({} as HistoryEntry),
    clearHistory: () => Promise.resolve(),
    getSettings: () => Promise.resolve(sampleSettings),
    saveSettings: (s: UserSettings) => Promise.resolve(s),
    listAgentAudit: () => Promise.resolve([]),
    listAgentSessions: () => Promise.resolve([]),
    revealAgentHttpToken: () => Promise.resolve(''),
    getAgentHttpStatus: () =>
      Promise.resolve({ running: false, address: '', error: '' }),
    testPostgresConnection: () => Promise.resolve(),
    importCurl: () => Promise.resolve(sampleRequest),
    importOpenApiFile: () => Promise.resolve(sampleCollection),
    importOpenApiUrl: () => Promise.resolve(sampleCollection),
    importPostmanV21: () => Promise.resolve(sampleCollection),
    importBrunoFile: () => Promise.resolve(sampleRequest),
    importHarFile: () => Promise.resolve(sampleCollection),
    importTapaArchiveFile: () => Promise.resolve(sampleSnapshot),
    exportCollectionPostman: () => Promise.resolve('{}'),
    exportCollectionOpenApiYaml: () => Promise.resolve(''),
    getSecretStorageStatus: () =>
      Promise.resolve({ degraded: false, message: '' }),
    exportDatabaseBackup: () => Promise.resolve('/tmp/backup.sqlite'),
    restoreDatabaseBackup: () => Promise.resolve({ staged: false, file: '' }),
    exportSecretsToFile: () =>
      Promise.resolve({ path: '', count: 0, missing: 0 }),
    openDataFolder: () => Promise.resolve(),
    importWsdlFile: () => Promise.resolve(sampleCollection),
    importWsdlUrl: () => Promise.resolve(sampleCollection),
    connectSocketIo: () =>
      Promise.resolve({
        id: 'sio-1',
        protocol: 'socketio',
        url: 'http://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    emitSocketIo: () =>
      Promise.resolve({
        id: 'sio-1',
        protocol: 'socketio',
        url: 'http://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    clearExternalSecretCache: () => Promise.resolve(),
    importInsomniaV4: () => Promise.resolve(sampleCollection),
    exportCollectionOpenApi: () => Promise.resolve('{}'),
    exportTapaArchive: () => Promise.resolve('{}'),
    importTapaArchive: () => Promise.resolve(sampleSnapshot),
    saveSchematicaInstance: (i: SchematicaInstance) => Promise.resolve(i),
    deleteSchematicaInstance: () => Promise.resolve(),
    listSchematicaProjects: () => Promise.resolve([]),
    pullSchematicaProject: () => Promise.resolve(sampleCollection),
    previewSchematicaDiff: () => Promise.resolve([]),
    pushByobSync: () => Promise.resolve(),
    pullByobSync: () => Promise.resolve(sampleSnapshot),
    setByobToken: () => Promise.resolve(),
    pushSchematicaExample: () => Promise.resolve(),
    connectWebSocket: () =>
      Promise.resolve({
        id: 'ws-1',
        protocol: 'websocket',
        url: 'ws://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    sendWebSocket: () =>
      Promise.resolve({
        id: 'ws-1',
        protocol: 'websocket',
        url: 'ws://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    connectSse: () =>
      Promise.resolve({
        id: 'sse-1',
        protocol: 'sse',
        url: 'http://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    getStreamUpdates: () =>
      Promise.resolve({
        id: 'ws-1',
        protocol: 'websocket',
        url: 'ws://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    getStreamSession: () =>
      Promise.resolve({
        id: 'ws-1',
        protocol: 'websocket',
        url: 'ws://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    disconnectStream: () =>
      Promise.resolve({
        id: 'ws-1',
        protocol: 'websocket',
        url: 'ws://localhost',
        connected: false,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    startMockServer: () =>
      Promise.resolve({
        running: false,
        port: 4010,
        baseUrl: '',
        routeCount: 0,
        logs: [],
      }),
    stopMockServer: () =>
      Promise.resolve({
        running: false,
        port: 4010,
        baseUrl: '',
        routeCount: 0,
        logs: [],
      }),
    getMockServerStatus: () =>
      Promise.resolve({
        running: false,
        port: 4010,
        baseUrl: '',
        routeCount: 0,
        logs: [],
      }),
    discoverGrpcServices: () => Promise.resolve([]),
    invokeGrpcUnary: () =>
      Promise.resolve({
        statusCode: 'OK',
        responseJson: '{}',
        responseHeaders: [],
        durationMs: 1,
      }),
    previewByobConflicts: () => Promise.resolve([]),
    resolveByobConflict: () => Promise.resolve(),
    listSchematicaNotes: () => Promise.resolve([]),
    postSchematicaNote: () =>
      Promise.resolve({ id: 'n1', author: 'user', body: '', createdAt: '' }),
    parseDeepLink: () =>
      Promise.resolve({ kind: 'request', targetId: 'req-1' }),
    runLoadTest: () =>
      Promise.resolve({
        totalRequests: 0,
        successCount: 0,
        errorCount: 0,
        errorRatePct: 0,
        elapsedMs: 0,
        rps: 0,
        totalBytes: 0,
        bytesPerSec: 0,
        minMs: 0,
        avgMs: 0,
        p50Ms: 0,
        p90Ms: 0,
        p95Ms: 0,
        p99Ms: 0,
        p999Ms: 0,
        maxMs: 0,
        statusCounts: {},
        errorCounts: {},
        errorPayloads: {},
        sampleErrors: [],
        timeline: [],
        histogram: [],
        thresholds: [],
        activeVUs: 0,
        warmupActive: false,
        done: true,
        progressPct: 100,
      }),
    listLoadTestReports: () => Promise.resolve([]),
    saveLoadTestReport: (saved) => Promise.resolve(saved),
    deleteLoadTestReport: () => Promise.resolve(),
    startCaptureProxy: () =>
      Promise.resolve({ running: false, port: 8888, baseUrl: '', entries: [] }),
    stopCaptureProxy: () =>
      Promise.resolve({ running: false, port: 8888, baseUrl: '', entries: [] }),
    getCaptureProxyStatus: () =>
      Promise.resolve({ running: false, port: 8888, baseUrl: '', entries: [] }),
    clearCaptureProxy: () =>
      Promise.resolve({ running: false, port: 8888, baseUrl: '', entries: [] }),
    importCapturedTraffic: () => Promise.resolve(0),
    consumePendingLaunchAction: () => Promise.resolve({ kind: 'none' }),
    getAppInfo: () =>
      Promise.resolve({ version: '1.0.0', os: 'linux', arch: 'amd64' }),
    checkForUpdates: () =>
      Promise.resolve({
        current: '1.0.0',
        latest: '',
        available: false,
        skipped: true,
        url: '',
        notes: '',
      }),
    openReleasePage: () => Promise.resolve(),
    startOAuth2Pkce: () => Promise.resolve('mock-pkce-token'),
    introspectGraphql: () =>
      Promise.resolve({ queryType: 'Query', mutationType: '', types: [] }),
    listWorkspaceCookies: () => Promise.resolve([]),
    deleteWorkspaceCookie: () => Promise.resolve(),
    clearWorkspaceCookies: () => Promise.resolve(),
    connectMqtt: () =>
      Promise.resolve({
        id: 'mqtt-1',
        protocol: 'mqtt',
        url: 'tcp://localhost:1883',
        connected: true,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    subscribeMqtt: () =>
      Promise.resolve({
        id: 'mqtt-1',
        protocol: 'mqtt',
        url: 'tcp://localhost:1883',
        connected: true,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    publishMqtt: () =>
      Promise.resolve({
        id: 'mqtt-1',
        protocol: 'mqtt',
        url: 'tcp://localhost:1883',
        connected: true,
        eventCount: 0,
        startedAt: '',
        events: [],
      }),
    setByobPassphrase: () => Promise.resolve(),
  };
}

class MockResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}
globalThis.ResizeObserver = MockResizeObserver;

describe('App', () => {
  it('renders Campfire Lantern shell, starter collection, and workbench', async () => {
    render(<App transport={createMockTransport()} />);
    await waitFor(() => {
      expect(screen.getAllByText('Starter Workspace').length).toBeGreaterThan(
        0,
      );
    });
    expect(screen.getAllByText('Echo GET Request').length).toBeGreaterThan(0);
    expect(screen.getByText('SQLite')).toBeTruthy();
    expect(screen.getByText('Your APIs. Your machine.')).toBeTruthy();
  });
});

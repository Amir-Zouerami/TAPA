import type {
  Folder,
  AppInfo,
  Collection,
  Environment,
  HttpRequest,
  HistoryEntry,
  SyncConflict,
  UserSettings,
  AgentSession,
  LaunchAction,
  UpdateStatus,
  StreamSession,
  RestoreOutcome,
  DeepLinkAction,
  GRPCMethodInfo,
  LoadTestConfig,
  LoadTestReport,
  RequestExample,
  SchematicaNote,
  AgentAuditEntry,
  AgentHTTPStatus,
  ExecutionResult,
  WorkspaceCookie,
  GRPCInvokeResult,
  MockServerStatus,
  ResolvedVariable,
  WorkspaceProfile,
  GRPCInvokeRequest,
  SchematicaProject,
  ContractDiffEntry,
  WorkspaceSnapshot,
  CaptureProxyStatus,
  SchematicaInstance,
  WorkspaceListState,
  SavedLoadTestReport,
  CollectionRunReport,
  SecretsExportOutcome,
  GraphQLSchemaSummary,
} from '@/shared/types/domain';

/**
 * Transport port isolating UI features from Wails IPC bindings.
 * Allows swapping in mock transports for Vitest or headless web previews.
 */
export interface WorkspaceTransport {
  getWorkspaceSnapshot(): Promise<WorkspaceSnapshot>;

  executeRequest(
    req: HttpRequest,
    activeEnvId: string,
    executionId: string,
  ): Promise<ExecutionResult>;
  cancelExecution(executionId: string): Promise<boolean>;
  /**
   * Runs a collection, once per row when `data` (CSV with a header row, or a
   * JSON array of objects) is given. `runId` lets `cancelExecution` stop it.
   */
  runCollection(
    collectionId: string,
    environmentId: string,
    runId: string,
    data?: string,
  ): Promise<CollectionRunReport>;

  inspectTemplateVariables(
    input: string,
    collectionId: string,
    environmentId: string,
  ): Promise<ResolvedVariable[]>;
  /**
   * Saves the complete payload of a response through a native "Save as" dialog.
   * Resolves with the chosen path, or '' when the user cancelled.
   */
  saveResponseToFile(
    executedAt: string,
    suggestedName: string,
  ): Promise<string>;
  /** Opens a native "Save as" dialog to write text content (returns '' if cancelled). */
  saveTextFile(suggestedName: string, content: string): Promise<string>;

  listWorkspaces(): Promise<WorkspaceListState>;
  createWorkspace(name: string, color: string): Promise<WorkspaceProfile>;
  updateWorkspace(
    id: string,
    name: string,
    color: string,
  ): Promise<WorkspaceProfile>;
  switchWorkspace(id: string): Promise<WorkspaceSnapshot>;
  deleteWorkspace(id: string): Promise<void>;
  filterResponseJson(rawJson: string, queryExpr: string): Promise<string>;
  /** Filters the complete (untruncated) body of a response identified by its `executedAt`. */
  filterResponseJsonByExecution(
    executedAt: string,
    queryExpr: string,
  ): Promise<string>;
  prettyFormatJson(raw: string): Promise<string>;
  generateCode(
    target: string,
    req: HttpRequest,
    environmentId: string,
  ): Promise<string>;

  saveCollection(col: Collection): Promise<Collection>;
  deleteCollection(id: string): Promise<void>;
  saveFolder(folder: Folder): Promise<Folder>;
  deleteFolder(id: string): Promise<void>;
  saveRequest(req: HttpRequest): Promise<HttpRequest>;
  deleteRequest(id: string): Promise<void>;
  /** Copies keep their secrets; each returns the new top-level entity. */
  duplicateRequest(id: string): Promise<HttpRequest>;
  duplicateFolder(id: string): Promise<Folder>;
  duplicateCollection(id: string): Promise<Collection>;
  saveExample(ex: RequestExample): Promise<RequestExample>;
  deleteExample(id: string): Promise<void>;

  saveEnvironment(env: Environment): Promise<Environment>;
  deleteEnvironment(id: string): Promise<void>;
  importDotEnv(
    envId: string,
    envName: string,
    rawDotEnv: string,
  ): Promise<Environment>;
  exportDotEnv(envId: string, includeSecrets: boolean): Promise<string>;
  revealEnvironmentSecret(envId: string, key: string): Promise<string>;

  listHistory(): Promise<HistoryEntry[]>;
  /** One history entry including its full request snapshot (list calls leave it out). */
  getHistoryEntry(id: string): Promise<HistoryEntry>;
  toggleHistoryPin(id: string): Promise<HistoryEntry>;
  clearHistory(): Promise<void>;

  getSettings(): Promise<UserSettings>;
  saveSettings(settings: UserSettings): Promise<UserSettings>;
  listAgentAudit(limit?: number): Promise<AgentAuditEntry[]>;
  listAgentSessions(): Promise<AgentSession[]>;
  getAgentHttpStatus(): Promise<AgentHTTPStatus>;
  revealAgentHttpToken(): Promise<string>;
  testPostgresConnection(dsn: string): Promise<void>;

  importCurl(curlCmd: string): Promise<HttpRequest>;
  importOpenApiFile(rawSpec: string, sourceName: string): Promise<Collection>;
  importOpenApiUrl(specUrl: string): Promise<Collection>;
  importPostmanV21(rawJson: string): Promise<Collection>;
  importBrunoFile(raw: string, fileName: string): Promise<HttpRequest>;
  importHarFile(rawJson: string): Promise<Collection>;
  importTapaArchiveFile(path: string): Promise<WorkspaceSnapshot>;
  importWsdlFile(rawWsdl: string, sourceName: string): Promise<Collection>;
  importWsdlUrl(wsdlUrl: string): Promise<Collection>;
  importInsomniaV4(rawJson: string): Promise<Collection>;
  exportCollectionOpenApi(collectionId: string): Promise<string>;
  exportTapaArchive(): Promise<string>;
  exportCollectionPostman(collectionId: string): Promise<string>;
  exportCollectionOpenApiYaml(collectionId: string): Promise<string>;
  exportDatabaseBackup(): Promise<string>;
  /** Asks for a backup file and queues it to replace the data on the next start. */
  restoreDatabaseBackup(): Promise<RestoreOutcome>;
  /** Saves every keychain secret, in plain text, to a file the user picks. Values stay in the backend. */
  exportSecretsToFile(): Promise<SecretsExportOutcome>;
  /** Shows TAPA's data folder in the file manager. */
  openDataFolder(): Promise<void>;
  getSecretStorageStatus(): Promise<{ degraded: boolean; message: string }>;
  importTapaArchive(rawJson: string): Promise<WorkspaceSnapshot>;

  saveSchematicaInstance(
    inst: SchematicaInstance,
    token: string,
  ): Promise<SchematicaInstance>;
  deleteSchematicaInstance(id: string): Promise<void>;
  listSchematicaProjects(instanceId: string): Promise<SchematicaProject[]>;
  pullSchematicaProject(
    instanceId: string,
    projectId: string,
  ): Promise<Collection>;
  previewSchematicaDiff(
    instanceId: string,
    projectId: string,
    collectionId: string,
  ): Promise<ContractDiffEntry[]>;

  pushByobSync(): Promise<void>;
  pullByobSync(): Promise<WorkspaceSnapshot>;
  setByobToken(token: string): Promise<void>;

  pushSchematicaExample(
    collectionId: string,
    requestId: string,
    exampleId: string,
  ): Promise<void>;

  /** `insecureTls` skips certificate verification (self-signed development servers). */
  connectWebSocket(
    url: string,
    headers: Record<string, string>,
    insecureTls?: boolean,
  ): Promise<StreamSession>;
  sendWebSocket(sessionId: string, payload: string): Promise<StreamSession>;
  connectSocketIo(
    url: string,
    namespace: string,
    authJson: string,
    headers: Record<string, string>,
    insecureTls?: boolean,
  ): Promise<StreamSession>;
  emitSocketIo(
    sessionId: string,
    event: string,
    payload: string,
  ): Promise<StreamSession>;
  clearExternalSecretCache(): Promise<void>;
  connectSse(
    url: string,
    headers: Record<string, string>,
    insecureTls?: boolean,
  ): Promise<StreamSession>;
  getStreamSession(sessionId: string): Promise<StreamSession>;
  /**
   * Like `getStreamSession`, but `events` holds only those logged after the
   * first `sinceCount` ones (`eventCount` is still the running total).
   */
  getStreamUpdates(
    sessionId: string,
    sinceCount: number,
  ): Promise<StreamSession>;
  disconnectStream(sessionId: string): Promise<StreamSession>;

  startMockServer(port: number): Promise<MockServerStatus>;
  stopMockServer(): Promise<MockServerStatus>;
  getMockServerStatus(): Promise<MockServerStatus>;

  discoverGrpcServices(
    target: string,
    protoContent: string,
    useTls: boolean,
    insecureTls: boolean,
  ): Promise<GRPCMethodInfo[]>;
  invokeGrpcUnary(req: GRPCInvokeRequest): Promise<GRPCInvokeResult>;

  previewByobConflicts(): Promise<SyncConflict[]>;
  resolveByobConflict(
    entityType: string,
    entityId: string,
    resolution: 'local' | 'remote',
  ): Promise<void>;

  listSchematicaNotes(
    collectionId: string,
    requestId: string,
  ): Promise<SchematicaNote[]>;
  postSchematicaNote(
    collectionId: string,
    requestId: string,
    body: string,
  ): Promise<SchematicaNote>;

  parseDeepLink(rawUri: string): Promise<DeepLinkAction>;

  runLoadTest(
    cfg: LoadTestConfig,
    executionId: string,
  ): Promise<LoadTestReport>;
  listLoadTestReports(): Promise<SavedLoadTestReport[]>;
  saveLoadTestReport(saved: SavedLoadTestReport): Promise<SavedLoadTestReport>;
  deleteLoadTestReport(id: string): Promise<void>;
  startCaptureProxy(port: number): Promise<CaptureProxyStatus>;
  stopCaptureProxy(): Promise<CaptureProxyStatus>;
  getCaptureProxyStatus(): Promise<CaptureProxyStatus>;
  clearCaptureProxy(): Promise<CaptureProxyStatus>;
  importCapturedTraffic(
    entryIds: string[],
    collectionId: string,
  ): Promise<number>;

  consumePendingLaunchAction(): Promise<LaunchAction>;
  getAppInfo(): Promise<AppInfo>;
  /**
   * Asks the release feed for a newer version. An automatic check (`manual`
   * false) is skipped by the backend when the user turned checks off.
   */
  checkForUpdates(manual: boolean): Promise<UpdateStatus>;
  /** Opens the newest release page in the default browser. */
  openReleasePage(): Promise<void>;
  startOAuth2Pkce(
    collectionId: string,
    activeEnvId: string,
    authUrl: string,
    tokenUrl: string,
    clientId: string,
    clientSecret: string,
    scope: string,
  ): Promise<string>;
  introspectGraphql(
    req: HttpRequest,
    activeEnvId: string,
  ): Promise<GraphQLSchemaSummary>;
  listWorkspaceCookies(): Promise<WorkspaceCookie[]>;
  deleteWorkspaceCookie(
    domain: string,
    path: string,
    name: string,
  ): Promise<void>;
  clearWorkspaceCookies(): Promise<void>;
  connectMqtt(
    brokerUrl: string,
    clientId: string,
    username: string,
    password: string,
    insecureTls?: boolean,
  ): Promise<StreamSession>;
  subscribeMqtt(
    sessionId: string,
    topic: string,
    qos: number,
  ): Promise<StreamSession>;
  publishMqtt(
    sessionId: string,
    topic: string,
    payload: string,
    qos: number,
    retain: boolean,
  ): Promise<StreamSession>;
  setByobPassphrase(passphrase: string): Promise<void>;
}

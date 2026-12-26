import type { SchematicaInstance } from './domainIntegrations';
import type {
  UserSettings,
  StorageBackend,
  SchematicaSyncMode,
} from './domainSettings';
import type {
  KeyValue,
  AuthConfig,
  HTTPMethod,
  HttpRequest,
  RequestExample,
  AssertionResult,
  ExecutionResult,
} from './domainRequest';

export interface Collection {
  id: string;
  name: string;
  description?: string;
  sharedAuth: AuthConfig;
  sharedHeaders: KeyValue[];
  variables: KeyValue[];
  schematicaInstanceId?: string;
  schematicaProjectId?: string;
  syncMode?: SchematicaSyncMode;
  position: number;
  updatedAt: string;
}

export interface Folder {
  id: string;
  collectionId: string;
  parentId?: string;
  name: string;
  description?: string;
  sharedAuth: AuthConfig;
  sharedHeaders: KeyValue[];
  position: number;
  updatedAt: string;
}

export interface Environment {
  id: string;
  name: string;
  isGlobal?: boolean;
  variables: KeyValue[];
  updatedAt: string;
}

export interface HistoryEntry {
  id: string;
  requestId?: string;
  method: HTTPMethod;
  url: string;
  resolvedUrl?: string;
  statusCode: number;
  responseStatusText?: string;
  durationMs: number;
  sizeBytes: number;
  pinned: boolean;
  requestSnapshot?: string;
  /** What the server answered, kept next to the request; only present on a single-entry load. */
  response?: ExecutionResult;
  executedAt: string;
}

export interface ResolvedVariable {
  name: string;
  value: string;
  scope: string;
  found: boolean;
  /** True when the value comes from a secret variable and must be masked in the UI. */
  isSecret: boolean;
}

export interface CollectionRunItem {
  /** 1-based data row this item ran with; absent for a run without data. */
  iteration?: number;
  requestId: string;
  requestName: string;
  method: HTTPMethod;
  url: string;
  statusCode: number;
  durationMs: number;
  passedAssertions: number;
  failedAssertions: number;
  assertions: AssertionResult[];
  error?: string;
}

export interface CollectionRunReport {
  collectionId: string;
  collectionName: string;
  environmentId?: string;
  startedAt: string;
  durationMs: number;
  /** Data rows the collection ran over; absent for a plain run. */
  iterations?: number;
  cancelled?: boolean;
  totalRequests: number;
  passedAssertions: number;
  failedAssertions: number;
  items: CollectionRunItem[];
}

export interface WorkspaceProfile {
  id: string;
  name: string;
  color: string;
  createdAt: string;
}

export interface WorkspaceListState {
  activeId: string;
  profiles: WorkspaceProfile[];
}

export interface WorkspaceSnapshot {
  storageBackend: StorageBackend;
  collections: Collection[];
  folders: Folder[];
  requests: HttpRequest[];
  examples: RequestExample[];
  environments: Environment[];
  history: HistoryEntry[];
  settings: UserSettings;
  schematicaInstances: SchematicaInstance[];
}

/**
 * Deep-link kinds produced by the Go parser; `unknown` is the adapter's
 * explicit bucket for kinds this frontend does not understand yet.
 */
export type DeepLinkKind =
  | 'request'
  | 'collection'
  | 'env'
  | 'schematica'
  | 'send'
  | 'unknown';

export type LaunchActionKind = 'none' | 'deeplink' | 'archive';

export interface DeepLinkAction {
  kind: DeepLinkKind;
  targetId?: string;
  secondary?: string;
  method?: string;
  url?: string;
}

export interface LaunchAction {
  kind: LaunchActionKind;
  deepLink?: DeepLinkAction;
  filePath?: string;
}

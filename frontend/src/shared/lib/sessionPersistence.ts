import { scrubRequest } from '@/shared/lib/scrub';
import { isHttpMethod } from '@/shared/types/domain';
import type { OpenTab } from '@/shared/stores/workspaceTypes';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import type {
  KeyValue,
  AuthType,
  AuthConfig,
  BodyFormat,
  HttpRequest,
  WorkspaceSnapshot,
} from '@/shared/types/domain';

export const SESSION_TABS_KEY = 'tapa:open_tabs';
export const SESSION_ACTIVE_TAB_KEY = 'tapa:active_tab';
export const SESSION_ACTIVE_ENV_KEY = 'tapa:active_env';

/** A single draft above this size is not persisted (the tab itself still is). */
export const MAX_DRAFT_BYTES = 256 * 1024;

/** localStorage is ~5 MB per origin; stay well below it. */
export const MAX_SESSION_BYTES = 2 * 1024 * 1024;

const BODY_FORMATS: readonly BodyFormat[] = [
  'none',
  'json',
  'xml',
  'graphql',
  'form-data',
  'x-www-form-urlencoded',
  'raw',
  'binary',
];

const AUTH_TYPES: readonly AuthType[] = [
  'inherit',
  'none',
  'bearer',
  'basic',
  'apikey',
  'oauth2',
  'digest',
  'awssigv4',
];

const SECRET_AUTH_FIELDS = [
  'bearerToken',
  'basicPassword',
  'apiKeyValue',
  'oauth2Token',
  'oauth2Secret',
  'digestPassword',
  'awsAccessKey',
  'awsSecretKey',
  'awsSessionToken',
] as const satisfies ReadonlyArray<keyof AuthConfig>;

/**
 * Entry in the persisted tab list. `draft` is present only for tabs holding
 * unsaved edits (or never-saved blank tabs) and is stored without credentials.
 */
export interface PersistedTab {
  id: string;
  pinned: boolean;
  draft?: Partial<HttpRequest>;
}

export interface PersistedSession {
  tabs: PersistedTab[];
  activeTabId: string | null;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/**
 * Removes credentials from a request before it is written to localStorage: auth secrets and
 * everything the shared scrubber treats as sensitive (headers, cookies, URL and body values).
 * Restoring a draft therefore never resurrects a token from disk-backed storage.
 */
export function stripSecrets(request: HttpRequest): HttpRequest {
  const auth: AuthConfig = { ...request.auth };

  for (const field of SECRET_AUTH_FIELDS) {
    auth[field] = undefined;
  }

  // Blank (rather than mark) removed values: a restored draft is edited again, and a literal
  // marker would be sent as a credential if the user did not notice it.
  return scrubRequest({ ...request, auth }, '');
}

function restoreSavedSecrets(
  draft: HttpRequest,
  saved: HttpRequest | undefined,
): HttpRequest {
  if (!saved || saved.auth.type !== draft.auth.type) return draft;

  const auth: AuthConfig = { ...draft.auth };

  for (const field of SECRET_AUTH_FIELDS) {
    const savedValue = saved.auth[field];
    if (!auth[field] && savedValue) auth[field] = savedValue;
  }

  return { ...draft, auth };
}

function serializeEntry(tab: OpenTab): PersistedTab {
  const entry: PersistedTab = { id: tab.id, pinned: tab.pinned };

  if (!tab.dirty) return entry;

  const draft = stripSecrets(tab.request);

  if (JSON.stringify(draft).length <= MAX_DRAFT_BYTES) entry.draft = draft;

  return entry;
}

/**
 * Serializes the open tabs, dropping drafts (oldest tabs first kept) once the
 * total would exceed the storage budget so a huge body can never make the
 * write fail and lose the whole session.
 */
export function serializeSession(tabs: OpenTab[]): string {
  const entries = tabs.map(serializeEntry);
  let json = JSON.stringify(entries);

  for (let i = entries.length - 1; json.length > MAX_SESSION_BYTES; i -= 1) {
    const entry = entries[i];
    if (!entry) break;

    delete entry.draft;
    json = JSON.stringify(entries);
  }

  return json;
}

/**
 * Persists tab ids, pin state, unsaved drafts and the active tab. Storage
 * failures (quota, locked-down WebView) are ignored: session restore is a
 * convenience and must never break editing.
 */
export function saveSession(tabs: OpenTab[], activeTabId: string | null): void {
  try {
    localStorage.setItem(SESSION_TABS_KEY, serializeSession(tabs));

    if (activeTabId) {
      localStorage.setItem(SESSION_ACTIVE_TAB_KEY, activeTabId);
    } else {
      localStorage.removeItem(SESSION_ACTIVE_TAB_KEY);
    }
  } catch {
    // Quota or access errors are non-fatal.
  }
}

function readString(
  source: Record<string, unknown>,
  key: string,
): string | undefined {
  const value = source[key];

  return typeof value === 'string' ? value : undefined;
}

function readNumber(
  source: Record<string, unknown>,
  key: string,
): number | undefined {
  const value = source[key];

  return typeof value === 'number' && Number.isFinite(value)
    ? value
    : undefined;
}

function readBoolean(
  source: Record<string, unknown>,
  key: string,
): boolean | undefined {
  const value = source[key];

  return typeof value === 'boolean' ? value : undefined;
}

function readKeyValues(
  source: Record<string, unknown>,
  key: string,
): KeyValue[] | undefined {
  const value = source[key];
  if (!Array.isArray(value)) return undefined;

  const rows: KeyValue[] = [];

  for (const item of value as unknown[]) {
    if (!isRecord(item)) continue;

    const id = readString(item, 'id');
    const rowKey = readString(item, 'key');
    const rowValue = readString(item, 'value');
    const enabled = readBoolean(item, 'enabled');

    if (id === undefined || rowKey === undefined || rowValue === undefined) {
      continue;
    }

    rows.push({
      id,
      key: rowKey,
      value: rowValue,
      enabled: enabled ?? true,
      isSecret: readBoolean(item, 'isSecret'),
      description: readString(item, 'description'),
    });
  }

  return rows;
}

function isAuthType(value: string): value is AuthType {
  return (AUTH_TYPES as readonly string[]).includes(value);
}

function isBodyFormat(value: string): value is BodyFormat {
  return (BODY_FORMATS as readonly string[]).includes(value);
}

/**
 * Accepts only the auth type and non-secret connection details; credentials are
 * never persisted, so they are never read back either.
 */
function readAuth(source: Record<string, unknown>): AuthConfig | undefined {
  const raw = source.auth;
  if (!isRecord(raw)) return undefined;

  const type = readString(raw, 'type');
  if (type === undefined || !isAuthType(type)) return undefined;

  return {
    type,
    basicUsername: readString(raw, 'basicUsername'),
    apiKeyName: readString(raw, 'apiKeyName'),
    apiKeyIn: readString(raw, 'apiKeyIn'),
    oauth2AuthUrl: readString(raw, 'oauth2AuthUrl'),
    oauth2TokenUrl: readString(raw, 'oauth2TokenUrl'),
    oauth2ClientId: readString(raw, 'oauth2ClientId'),
    oauth2Scope: readString(raw, 'oauth2Scope'),
    digestUsername: readString(raw, 'digestUsername'),
    awsRegion: readString(raw, 'awsRegion'),
    awsService: readString(raw, 'awsService'),
  };
}

/**
 * Validates an untrusted persisted draft field by field and returns only
 * well-typed values; anything malformed is dropped so normalisation fills in
 * defaults instead of the UI receiving a wrongly shaped request.
 */
export function sanitizeDraft(raw: unknown): Partial<HttpRequest> | null {
  if (!isRecord(raw)) return null;

  const id = readString(raw, 'id');
  if (!id) return null;

  const method = readString(raw, 'method');
  const bodyFormat = readString(raw, 'bodyFormat');
  const graphQL = isRecord(raw.graphQL) ? raw.graphQL : undefined;

  return {
    id,
    collectionId: readString(raw, 'collectionId'),
    folderId: readString(raw, 'folderId'),
    name: readString(raw, 'name'),
    description: readString(raw, 'description'),
    method: method !== undefined && isHttpMethod(method) ? method : undefined,
    url: readString(raw, 'url'),
    queryParams: readKeyValues(raw, 'queryParams'),
    pathParams: readKeyValues(raw, 'pathParams'),
    headers: readKeyValues(raw, 'headers'),
    cookies: readKeyValues(raw, 'cookies'),
    auth: readAuth(raw),
    bodyFormat:
      bodyFormat !== undefined && isBodyFormat(bodyFormat)
        ? bodyFormat
        : undefined,
    body: readString(raw, 'body'),
    graphQL: graphQL
      ? {
          query: readString(graphQL, 'query') ?? '',
          variables: readString(graphQL, 'variables') ?? '{}',
        }
      : undefined,
    binaryFilePath: readString(raw, 'binaryFilePath'),
    timeoutMs: readNumber(raw, 'timeoutMs'),
    followRedirects: readBoolean(raw, 'followRedirects'),
    maxRedirects: readNumber(raw, 'maxRedirects'),
    stripReferer: readBoolean(raw, 'stripReferer'),
    verifySsl: readBoolean(raw, 'verifySsl'),
    caCertPath: readString(raw, 'caCertPath'),
    clientCertPath: readString(raw, 'clientCertPath'),
    clientKeyPath: readString(raw, 'clientKeyPath'),
    proxyUrl: readString(raw, 'proxyUrl'),
    autoEncodeUrl: readBoolean(raw, 'autoEncodeUrl'),
    preferHttp3: readBoolean(raw, 'preferHttp3'),
    preRequestScript: readString(raw, 'preRequestScript'),
    testScript: readString(raw, 'testScript'),
    position: readNumber(raw, 'position'),
    lifecycleStatus: readString(raw, 'lifecycleStatus'),
    schematicaEndpointId: readString(raw, 'schematicaEndpointId'),
    updatedAt: readString(raw, 'updatedAt'),
  };
}

/**
 * Reads and validates the persisted session. Corrupt JSON, non-array payloads
 * and malformed entries yield an empty/partial result rather than throwing.
 */
export function loadSession(): PersistedSession {
  let tabs: PersistedTab[] = [];

  try {
    const parsed: unknown = JSON.parse(
      localStorage.getItem(SESSION_TABS_KEY) ?? 'null',
    );

    if (Array.isArray(parsed)) {
      for (const entry of parsed as unknown[]) {
        if (!isRecord(entry)) continue;

        const id = readString(entry, 'id');
        if (!id) continue;

        const draft = sanitizeDraft(entry.draft);

        tabs.push({
          id,
          pinned: entry.pinned === true,
          ...(draft?.id === id ? { draft } : {}),
        });
      }
    }
  } catch {
    tabs = [];
  }

  let activeTabId: string | null = null;

  try {
    activeTabId = localStorage.getItem(SESSION_ACTIVE_TAB_KEY);
  } catch {
    activeTabId = null;
  }

  return { tabs, activeTabId };
}

/**
 * Rebuilds open tabs from the persisted session: tabs with an unsaved draft
 * come back dirty (never-saved ones are flagged `isNew`), tabs without one are
 * refreshed from the saved copy, and ids that no longer exist are dropped.
 */
export function restoreTabs(
  persisted: PersistedTab[],
  snapshot: Pick<WorkspaceSnapshot, 'requests' | 'settings'>,
): OpenTab[] {
  const tabs: OpenTab[] = [];

  for (const entry of persisted) {
    const saved = snapshot.requests.find((r) => r.id === entry.id);
    const base = {
      id: entry.id,
      pinned: entry.pinned,
      result: null,
      executingId: null,
      error: null,
    };

    if (entry.draft) {
      const draft = normalizeHttpRequest(entry.draft, snapshot.settings);

      tabs.push({
        ...base,
        request: restoreSavedSecrets(draft, saved),
        dirty: true,
        isNew: !saved,
        orphaned: false,
      });
    } else if (saved) {
      tabs.push({
        ...base,
        request: saved,
        dirty: false,
        isNew: false,
        orphaned: false,
      });
    }
  }

  return tabs;
}

export function readActiveEnvId(): string {
  try {
    return localStorage.getItem(SESSION_ACTIVE_ENV_KEY) ?? '';
  } catch {
    return '';
  }
}

export function writeActiveEnvId(envId: string): void {
  try {
    localStorage.setItem(SESSION_ACTIVE_ENV_KEY, envId);
  } catch {
    // Storage may be unavailable in restricted WebViews.
  }
}

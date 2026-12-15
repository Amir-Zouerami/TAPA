import type {
  AuthType,
  ThemeMode,
  BodyFormat,
  HTTPMethod,
  StorageBackend,
  StreamDirection,
  RealtimeProtocol,
  SchematicaSyncMode,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

const warned = new Set<string>();

/**
 * Looks up a Go enum value in its mapping table. Values the table does not
 * know (a newer backend, corrupted data) fall back to an explicit default and
 * are reported once, instead of leaking `undefined` into typed code.
 */
export function mapEnum<T>(
  table: Readonly<Record<string, T | undefined>>,
  value: string,
  fallback: NoInfer<T>,
  context: string,
): T {
  const mapped = table[value];

  if (mapped !== undefined) return mapped;

  const key = `${context}:${value}`;

  if (!warned.has(key)) {
    warned.add(key);
    console.warn(`Unknown ${context} value from backend: "${value}"`);
  }

  return fallback;
}

/*
 * Zero-value policy: Go serialises an unset enum as "". Each table maps it to
 * what the backend itself does with the empty value (verified against the Go
 * execution path), not to a convenient UI default.
 */

const HTTP_METHOD_FROM_WAILS: Record<DomainModels.HTTPMethod, HTTPMethod> = {
  [DomainModels.HTTPMethod.$zero]: 'GET',
  [DomainModels.HTTPMethod.MethodGET]: 'GET',
  [DomainModels.HTTPMethod.MethodQUERY]: 'QUERY',
  [DomainModels.HTTPMethod.MethodPOST]: 'POST',
  [DomainModels.HTTPMethod.MethodPUT]: 'PUT',
  [DomainModels.HTTPMethod.MethodPATCH]: 'PATCH',
  [DomainModels.HTTPMethod.MethodDELETE]: 'DELETE',
  [DomainModels.HTTPMethod.MethodOPTIONS]: 'OPTIONS',
  [DomainModels.HTTPMethod.MethodHEAD]: 'HEAD',
};

export const HTTP_METHOD_TO_WAILS: Record<HTTPMethod, DomainModels.HTTPMethod> =
  {
    GET: DomainModels.HTTPMethod.MethodGET,
    QUERY: DomainModels.HTTPMethod.MethodQUERY,
    POST: DomainModels.HTTPMethod.MethodPOST,
    PUT: DomainModels.HTTPMethod.MethodPUT,
    PATCH: DomainModels.HTTPMethod.MethodPATCH,
    DELETE: DomainModels.HTTPMethod.MethodDELETE,
    OPTIONS: DomainModels.HTTPMethod.MethodOPTIONS,
    HEAD: DomainModels.HTTPMethod.MethodHEAD,
  };

const BODY_FORMAT_FROM_WAILS: Record<DomainModels.BodyFormat, BodyFormat> = {
  [DomainModels.BodyFormat.$zero]: 'none',
  [DomainModels.BodyFormat.BodyNone]: 'none',
  [DomainModels.BodyFormat.BodyJSON]: 'json',
  [DomainModels.BodyFormat.BodyXML]: 'xml',
  [DomainModels.BodyFormat.BodyGraphQL]: 'graphql',
  [DomainModels.BodyFormat.BodyFormData]: 'form-data',
  [DomainModels.BodyFormat.BodyURLEncoded]: 'x-www-form-urlencoded',
  [DomainModels.BodyFormat.BodyRaw]: 'raw',
  [DomainModels.BodyFormat.BodyBinary]: 'binary',
};

export const BODY_FORMAT_TO_WAILS: Record<BodyFormat, DomainModels.BodyFormat> =
  {
    none: DomainModels.BodyFormat.BodyNone,
    json: DomainModels.BodyFormat.BodyJSON,
    xml: DomainModels.BodyFormat.BodyXML,
    graphql: DomainModels.BodyFormat.BodyGraphQL,
    'form-data': DomainModels.BodyFormat.BodyFormData,
    'x-www-form-urlencoded': DomainModels.BodyFormat.BodyURLEncoded,
    raw: DomainModels.BodyFormat.BodyRaw,
    binary: DomainModels.BodyFormat.BodyBinary,
  };

/**
 * An empty request auth type means "inherit" to the Go resolver (see
 * prepareExecution), so it must surface as `inherit`, never `none`: showing
 * "No Auth" and re-saving it would silently disable inherited collection auth.
 */
const AUTH_TYPE_FROM_WAILS: Record<DomainModels.AuthType, AuthType> = {
  [DomainModels.AuthType.$zero]: 'inherit',
  [DomainModels.AuthType.AuthInherit]: 'inherit',
  [DomainModels.AuthType.AuthNone]: 'none',
  [DomainModels.AuthType.AuthBearer]: 'bearer',
  [DomainModels.AuthType.AuthBasic]: 'basic',
  [DomainModels.AuthType.AuthAPIKey]: 'apikey',
  [DomainModels.AuthType.AuthOAuth2]: 'oauth2',
  [DomainModels.AuthType.AuthDigest]: 'digest',
  [DomainModels.AuthType.AuthAWSSigV4]: 'awssigv4',
};

export const AUTH_TYPE_TO_WAILS: Record<AuthType, DomainModels.AuthType> = {
  inherit: DomainModels.AuthType.AuthInherit,
  none: DomainModels.AuthType.AuthNone,
  bearer: DomainModels.AuthType.AuthBearer,
  basic: DomainModels.AuthType.AuthBasic,
  apikey: DomainModels.AuthType.AuthAPIKey,
  oauth2: DomainModels.AuthType.AuthOAuth2,
  digest: DomainModels.AuthType.AuthDigest,
  awssigv4: DomainModels.AuthType.AuthAWSSigV4,
};

const STORAGE_FROM_WAILS: Record<DomainModels.StorageBackend, StorageBackend> =
  {
    [DomainModels.StorageBackend.$zero]: 'sqlite',
    [DomainModels.StorageBackend.StorageSQLite]: 'sqlite',
    [DomainModels.StorageBackend.StoragePostgres]: 'postgres',
  };

export const STORAGE_TO_WAILS: Record<
  StorageBackend,
  DomainModels.StorageBackend
> = {
  sqlite: DomainModels.StorageBackend.StorageSQLite,
  postgres: DomainModels.StorageBackend.StoragePostgres,
};

const THEME_FROM_WAILS: Record<DomainModels.ThemeMode, ThemeMode> = {
  [DomainModels.ThemeMode.$zero]: 'dark',
  [DomainModels.ThemeMode.ThemeLight]: 'light',
  [DomainModels.ThemeMode.ThemeDark]: 'dark',
  [DomainModels.ThemeMode.ThemeSystem]: 'system',
};

export const THEME_TO_WAILS: Record<ThemeMode, DomainModels.ThemeMode> = {
  light: DomainModels.ThemeMode.ThemeLight,
  dark: DomainModels.ThemeMode.ThemeDark,
  system: DomainModels.ThemeMode.ThemeSystem,
};

const SYNC_MODE_FROM_WAILS: Record<
  Exclude<
    DomainModels.SchematicaSyncMode,
    DomainModels.SchematicaSyncMode.$zero
  >,
  SchematicaSyncMode
> = {
  [DomainModels.SchematicaSyncMode.SchematicaManual]: 'manual',
  [DomainModels.SchematicaSyncMode.SchematicaAuto]: 'auto',
  [DomainModels.SchematicaSyncMode.SchematicaReadOnly]: 'readonly',
};

export const SYNC_MODE_TO_WAILS: Record<
  SchematicaSyncMode,
  DomainModels.SchematicaSyncMode
> = {
  manual: DomainModels.SchematicaSyncMode.SchematicaManual,
  auto: DomainModels.SchematicaSyncMode.SchematicaAuto,
  readonly: DomainModels.SchematicaSyncMode.SchematicaReadOnly,
};

const PROTOCOL_FROM_WAILS: Partial<
  Record<DomainModels.RealtimeProtocol, RealtimeProtocol>
> = {
  [DomainModels.RealtimeProtocol.ProtocolWebSocket]: 'websocket',
  [DomainModels.RealtimeProtocol.ProtocolSSE]: 'sse',
  [DomainModels.RealtimeProtocol.ProtocolMQTT]: 'mqtt',
  [DomainModels.RealtimeProtocol.ProtocolSocketIO]: 'socketio',
};

const DIRECTION_FROM_WAILS: Partial<
  Record<DomainModels.StreamDirection, StreamDirection>
> = {
  [DomainModels.StreamDirection.DirIncoming]: 'incoming',
  [DomainModels.StreamDirection.DirOutgoing]: 'outgoing',
  [DomainModels.StreamDirection.DirSystem]: 'system',
};

export function httpMethodFromWails(
  value: DomainModels.HTTPMethod,
): HTTPMethod {
  return mapEnum(HTTP_METHOD_FROM_WAILS, value, 'GET', 'HTTP method');
}

export function bodyFormatFromWails(
  value: DomainModels.BodyFormat,
): BodyFormat {
  return mapEnum(BODY_FORMAT_FROM_WAILS, value, 'none', 'body format');
}

/**
 * Maps a request-level auth type. Collection and folder shared auth pass
 * `zeroAs: 'none'` because an empty shared auth there means "nothing to apply".
 */
export function authTypeFromWails(
  value: DomainModels.AuthType,
  zeroAs?: AuthType,
): AuthType {
  if (value === DomainModels.AuthType.$zero && zeroAs) return zeroAs;

  return mapEnum(AUTH_TYPE_FROM_WAILS, value, 'inherit', 'auth type');
}

export function storageFromWails(
  value: DomainModels.StorageBackend,
): StorageBackend {
  return mapEnum(STORAGE_FROM_WAILS, value, 'sqlite', 'storage backend');
}

export function themeFromWails(value: DomainModels.ThemeMode): ThemeMode {
  return mapEnum(THEME_FROM_WAILS, value, 'dark', 'theme');
}

/**
 * Returns `undefined` for the unset mode so a collection without Schematica
 * linkage stays distinguishable from an explicit `manual` one.
 */
export function syncModeFromWails(
  value: DomainModels.SchematicaSyncMode | undefined,
): SchematicaSyncMode | undefined {
  if (value === undefined || value === DomainModels.SchematicaSyncMode.$zero) {
    return undefined;
  }

  return mapEnum(SYNC_MODE_FROM_WAILS, value, 'manual', 'sync mode');
}

export function protocolFromWails(
  value: DomainModels.RealtimeProtocol,
): RealtimeProtocol {
  return mapEnum(PROTOCOL_FROM_WAILS, value, 'websocket', 'stream protocol');
}

export function directionFromWails(
  value: DomainModels.StreamDirection,
): StreamDirection {
  return mapEnum(DIRECTION_FROM_WAILS, value, 'system', 'stream direction');
}

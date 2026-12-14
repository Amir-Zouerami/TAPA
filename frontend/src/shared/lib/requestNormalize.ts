import { newId } from '@/shared/lib/ids';
import { STARTER_COLLECTION_ID } from '@/shared/lib/collections';
import type { HttpRequest, UserSettings } from '@/shared/types/domain';

/**
 * Normalizes a parsed or partially populated HttpRequest payload so Go `null`
 * slices and omitted nested objects never crash array operations in React views.
 */
export function normalizeHttpRequest(
  raw: Partial<HttpRequest>,
  settings?: UserSettings,
): HttpRequest {
  return {
    id: raw.id ?? newId('req'),
    collectionId: raw.collectionId ?? STARTER_COLLECTION_ID,
    folderId: raw.folderId ?? '',
    name: raw.name ?? 'Untitled Request',
    description: raw.description ?? '',
    method: raw.method ?? 'GET',
    url: raw.url ?? '',
    queryParams: Array.isArray(raw.queryParams) ? raw.queryParams : [],
    pathParams: Array.isArray(raw.pathParams) ? raw.pathParams : [],
    headers: Array.isArray(raw.headers) ? raw.headers : [],
    cookies: Array.isArray(raw.cookies) ? raw.cookies : [],
    auth: raw.auth ?? { type: 'inherit' },
    bodyFormat: raw.bodyFormat ?? 'none',
    body: raw.body ?? '',
    graphQL: {
      query: raw.graphQL?.query ?? '',
      variables: raw.graphQL?.variables ?? '{}',
    },
    formData: Array.isArray(raw.formData) ? raw.formData : [],
    binaryFilePath: raw.binaryFilePath ?? '',
    timeoutMs: raw.timeoutMs ?? settings?.defaultTimeoutMs ?? 30000,
    followRedirects: raw.followRedirects ?? settings?.followRedirects ?? true,
    maxRedirects: raw.maxRedirects ?? settings?.maxRedirects ?? 10,
    stripReferer: raw.stripReferer ?? false,
    verifySsl: raw.verifySsl ?? settings?.verifySslDefault ?? true,
    caCertPath: raw.caCertPath ?? '',
    clientCertPath: raw.clientCertPath ?? '',
    clientKeyPath: raw.clientKeyPath ?? '',
    proxyUrl: raw.proxyUrl ?? '',
    autoEncodeUrl: raw.autoEncodeUrl ?? true,
    preferHttp3: raw.preferHttp3 ?? false,
    preRequestScript: raw.preRequestScript ?? '',
    testScript: raw.testScript ?? '',
    position: raw.position ?? 0,
    lifecycleStatus: raw.lifecycleStatus ?? '',
    schematicaEndpointId: raw.schematicaEndpointId ?? '',
    updatedAt: raw.updatedAt ?? new Date().toISOString(),
  };
}

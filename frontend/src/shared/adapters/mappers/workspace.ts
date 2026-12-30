import type {
  Folder,
  Collection,
  Environment,
  RequestExample,
  WorkspaceSnapshot,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

import { mapSettings } from './settings';
import { mapSchematicaInstance } from './integrations';
import { mapRequest, mapHistoryEntry } from './request';
import {
  storageFromWails,
  syncModeFromWails,
  SYNC_MODE_TO_WAILS,
} from './enums';
import {
  arr,
  mapAuth,
  toWailsAuth,
  mapKeyValue,
  toWailsKeyValue,
} from './common';

export {
  mapSettings,
  toWailsSettings,
  mapAgentSession,
  mapAgentAuditEntry,
} from './settings';
export {
  mapDeepLink,
  mapSyncConflict,
  mapContractDiff,
  mapLaunchAction,
  mapGraphQlSchema,
  mapSchematicaNote,
  mapWorkspaceCookie,
  mapSchematicaProject,
  mapSchematicaInstance,
  toWailsSchematicaInstance,
} from './integrations';

export function mapCollection(c: DomainModels.Collection): Collection {
  return {
    id: c.id,
    name: c.name,
    description: c.description,
    sharedAuth: mapAuth(c.sharedAuth),
    sharedHeaders: arr(c.sharedHeaders).map(mapKeyValue),
    variables: arr(c.variables).map(mapKeyValue),
    schematicaInstanceId: c.schematicaInstanceId,
    schematicaProjectId: c.schematicaProjectId,
    syncMode: syncModeFromWails(c.syncMode),
    position: c.position,
    updatedAt: c.updatedAt,
  };
}

export function toWailsCollection(c: Collection): DomainModels.Collection {
  return new DomainModels.Collection({
    id: c.id,
    name: c.name,
    description: c.description,
    sharedAuth: toWailsAuth(c.sharedAuth),
    sharedHeaders: c.sharedHeaders.map(toWailsKeyValue),
    variables: c.variables.map(toWailsKeyValue),
    schematicaInstanceId: c.schematicaInstanceId,
    schematicaProjectId: c.schematicaProjectId,
    syncMode: SYNC_MODE_TO_WAILS[c.syncMode ?? 'manual'],
    position: c.position,
  });
}

export function mapFolder(f: DomainModels.Folder): Folder {
  return {
    id: f.id,
    collectionId: f.collectionId,
    parentId: f.parentId,
    name: f.name,
    description: f.description,
    sharedAuth: mapAuth(f.sharedAuth),
    sharedHeaders: arr(f.sharedHeaders).map(mapKeyValue),
    position: f.position,
    updatedAt: f.updatedAt,
  };
}

export function toWailsFolder(f: Folder): DomainModels.Folder {
  return new DomainModels.Folder({
    id: f.id,
    collectionId: f.collectionId,
    parentId: f.parentId,
    name: f.name,
    description: f.description,
    sharedAuth: toWailsAuth(f.sharedAuth),
    sharedHeaders: f.sharedHeaders.map(toWailsKeyValue),
    position: f.position,
  });
}

export function mapExample(ex: DomainModels.RequestExample): RequestExample {
  return {
    id: ex.id,
    requestId: ex.requestId,
    name: ex.name,
    statusCode: ex.statusCode,
    headers: arr(ex.headers).map(mapKeyValue),
    body: ex.body,
    createdAt: ex.createdAt,
    statusText: ex.statusText,
    protocol: ex.protocol,
    contentType: ex.contentType,
    cookies: arr(ex.cookies).map(mapKeyValue),
    sizeBytes: ex.sizeBytes,
    durationMs: ex.durationMs,
    request: ex.request
      ? {
          method: ex.request.method,
          url: ex.request.url,
          headers: arr(ex.request.headers).map(mapKeyValue),
          body: ex.request.body ?? '',
        }
      : undefined,
  };
}

export function toWailsExample(
  ex: RequestExample,
): DomainModels.RequestExample {
  return new DomainModels.RequestExample({
    id: ex.id,
    requestId: ex.requestId,
    name: ex.name,
    statusCode: ex.statusCode,
    headers: ex.headers.map(toWailsKeyValue),
    body: ex.body,
    statusText: ex.statusText,
    protocol: ex.protocol,
    contentType: ex.contentType,
    cookies: (ex.cookies ?? []).map(toWailsKeyValue),
    sizeBytes: ex.sizeBytes,
    durationMs: ex.durationMs,
    request: ex.request
      ? new DomainModels.ExampleRequest({
          method: ex.request.method,
          url: ex.request.url,
          headers: ex.request.headers.map(toWailsKeyValue),
          body: ex.request.body,
        })
      : undefined,
  });
}

export function mapEnvironment(e: DomainModels.Environment): Environment {
  return {
    id: e.id,
    name: e.name,
    isGlobal: e.isGlobal,
    variables: arr(e.variables).map(mapKeyValue),
    updatedAt: e.updatedAt,
  };
}

export function toWailsEnvironment(e: Environment): DomainModels.Environment {
  return new DomainModels.Environment({
    id: e.id,
    name: e.name,
    isGlobal: e.isGlobal ?? false,
    variables: e.variables.map(toWailsKeyValue),
  });
}

export function mapSnapshot(
  snap: DomainModels.WorkspaceSnapshot,
): WorkspaceSnapshot {
  return {
    storageBackend: storageFromWails(snap.storageBackend),
    collections: arr(snap.collections).map(mapCollection),
    folders: arr(snap.folders).map(mapFolder),
    requests: arr(snap.requests).map(mapRequest),
    examples: arr(snap.examples).map(mapExample),
    environments: arr(snap.environments).map(mapEnvironment),
    history: arr(snap.history).map(mapHistoryEntry),
    settings: mapSettings(snap.settings),
    schematicaInstances: arr(snap.schematicaInstances).map(
      mapSchematicaInstance,
    ),
  };
}

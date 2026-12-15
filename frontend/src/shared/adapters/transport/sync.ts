import type { WorkspaceTransport } from '@/shared/ports/transport';

import { arr } from '../mappers/common';
import * as SyncService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/syncservice';
import {
  mapSnapshot,
  mapCollection,
  mapSyncConflict,
  mapContractDiff,
  mapSchematicaNote,
  mapSchematicaProject,
  mapSchematicaInstance,
  toWailsSchematicaInstance,
} from '../mappers/workspace';

/**
 * Schematica contract sync and bring-your-own-backend (BYOB) sync.
 */
export const syncTransport: Pick<
  WorkspaceTransport,
  | 'saveSchematicaInstance'
  | 'deleteSchematicaInstance'
  | 'listSchematicaProjects'
  | 'pullSchematicaProject'
  | 'previewSchematicaDiff'
  | 'pushSchematicaExample'
  | 'listSchematicaNotes'
  | 'postSchematicaNote'
  | 'pushByobSync'
  | 'pullByobSync'
  | 'setByobToken'
  | 'setByobPassphrase'
  | 'previewByobConflicts'
  | 'resolveByobConflict'
> = {
  async saveSchematicaInstance(inst, token) {
    return mapSchematicaInstance(
      await SyncService.SaveSchematicaInstance(
        toWailsSchematicaInstance(inst),
        token,
      ),
    );
  },

  deleteSchematicaInstance(id) {
    return SyncService.DeleteSchematicaInstance(id);
  },

  async listSchematicaProjects(instanceId) {
    return arr(await SyncService.ListSchematicaProjects(instanceId)).map(
      mapSchematicaProject,
    );
  },

  async pullSchematicaProject(instanceId, projectId) {
    return mapCollection(
      await SyncService.PullSchematicaProject(instanceId, projectId),
    );
  },

  async previewSchematicaDiff(instanceId, projectId, collectionId) {
    const diffs = await SyncService.PreviewSchematicaDiff(
      instanceId,
      projectId,
      collectionId,
    );

    return arr(diffs).map(mapContractDiff);
  },

  pushSchematicaExample(collectionId, requestId, exampleId) {
    return SyncService.PushSchematicaExample(collectionId, requestId, exampleId);
  },

  async listSchematicaNotes(collectionId, requestId) {
    return arr(
      await SyncService.ListSchematicaNotes(collectionId, requestId),
    ).map(mapSchematicaNote);
  },

  async postSchematicaNote(collectionId, requestId, body) {
    return mapSchematicaNote(
      await SyncService.PostSchematicaNote(collectionId, requestId, body),
    );
  },

  pushByobSync() {
    return SyncService.PushBYOBSync();
  },

  async pullByobSync() {
    return mapSnapshot(await SyncService.PullBYOBSync());
  },

  setByobToken(token) {
    return SyncService.SetBYOBToken(token);
  },

  async setByobPassphrase(passphrase) {
    await SyncService.SetBYOBPassphrase(passphrase);
  },

  async previewByobConflicts() {
    return arr(await SyncService.PreviewBYOBConflicts()).map(mapSyncConflict);
  },

  resolveByobConflict(entityType, entityId, resolution) {
    return SyncService.ResolveBYOBConflict(entityType, entityId, resolution);
  },
};

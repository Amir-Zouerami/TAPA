import type { WorkspaceTransport } from '@/shared/ports/transport';

import { arr } from '../mappers/common';
import {
  mapRequest,
  toWailsRequest,
  mapHistoryEntry,
} from '../mappers/request';
import * as HostService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/hostservice';
import * as StreamService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/streamservice';
import * as WorkspaceService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/workspaceservice';
import * as WorkspaceDataService from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/services/workspacedataservice';
import {
  mapFolder,
  mapExample,
  mapSettings,
  mapDeepLink,
  mapSnapshot,
  mapCollection,
  toWailsFolder,
  mapEnvironment,
  toWailsExample,
  toWailsSettings,
  mapLaunchAction,
  mapAgentSession,
  toWailsCollection,
  toWailsEnvironment,
  mapWorkspaceCookie,
  mapAgentAuditEntry,
} from '../mappers/workspace';

/**
 * Persisted workspace entities: collections, folders, requests, examples,
 * environments, history, settings, cookies and launch handling.
 */
export const workspaceTransport: Pick<
  WorkspaceTransport,
  | 'saveCollection'
  | 'deleteCollection'
  | 'saveFolder'
  | 'deleteFolder'
  | 'saveRequest'
  | 'deleteRequest'
  | 'duplicateRequest'
  | 'duplicateFolder'
  | 'duplicateCollection'
  | 'saveExample'
  | 'deleteExample'
  | 'saveEnvironment'
  | 'deleteEnvironment'
  | 'importDotEnv'
  | 'exportDotEnv'
  | 'revealEnvironmentSecret'
  | 'listHistory'
  | 'getHistoryEntry'
  | 'toggleHistoryPin'
  | 'clearHistory'
  | 'getSettings'
  | 'saveSettings'
  | 'listAgentAudit'
  | 'listAgentSessions'
  | 'getAgentHttpStatus'
  | 'revealAgentHttpToken'
  | 'getAppInfo'
  | 'checkForUpdates'
  | 'openReleasePage'
  | 'testPostgresConnection'
  | 'getSecretStorageStatus'
  | 'listWorkspaceCookies'
  | 'deleteWorkspaceCookie'
  | 'clearWorkspaceCookies'
  | 'parseDeepLink'
  | 'consumePendingLaunchAction'
  | 'listWorkspaces'
  | 'createWorkspace'
  | 'updateWorkspace'
  | 'switchWorkspace'
  | 'deleteWorkspace'
> = {
  async saveCollection(col) {
    return mapCollection(
      await WorkspaceDataService.SaveCollection(toWailsCollection(col)),
    );
  },

  deleteCollection(id) {
    return WorkspaceDataService.DeleteCollection(id);
  },

  async saveFolder(folder) {
    return mapFolder(await WorkspaceDataService.SaveFolder(toWailsFolder(folder)));
  },

  deleteFolder(id) {
    return WorkspaceDataService.DeleteFolder(id);
  },

  async saveRequest(req) {
    return mapRequest(await WorkspaceDataService.SaveRequest(toWailsRequest(req)));
  },

  deleteRequest(id) {
    return WorkspaceDataService.DeleteRequest(id);
  },

  async duplicateRequest(id) {
    return mapRequest(await WorkspaceDataService.DuplicateRequest(id));
  },

  async duplicateFolder(id) {
    return mapFolder(await WorkspaceDataService.DuplicateFolder(id));
  },

  async duplicateCollection(id) {
    return mapCollection(await WorkspaceDataService.DuplicateCollection(id));
  },

  async saveExample(ex) {
    return mapExample(await WorkspaceDataService.SaveExample(toWailsExample(ex)));
  },

  deleteExample(id) {
    return WorkspaceDataService.DeleteExample(id);
  },

  async saveEnvironment(env) {
    return mapEnvironment(
      await WorkspaceDataService.SaveEnvironment(toWailsEnvironment(env)),
    );
  },

  deleteEnvironment(id) {
    return WorkspaceDataService.DeleteEnvironment(id);
  },

  async importDotEnv(envId, envName, rawDotEnv) {
    return mapEnvironment(
      await WorkspaceDataService.ImportDotEnv(envId, envName, rawDotEnv),
    );
  },

  exportDotEnv(envId, includeSecrets) {
    return WorkspaceDataService.ExportDotEnv(envId, includeSecrets);
  },

  revealEnvironmentSecret(envId, key) {
    return WorkspaceDataService.RevealEnvironmentSecret(envId, key);
  },

  async listHistory() {
    return arr(await WorkspaceDataService.ListHistory()).map(mapHistoryEntry);
  },

  async getHistoryEntry(id) {
    return mapHistoryEntry(await WorkspaceDataService.GetHistoryEntry(id));
  },

  async toggleHistoryPin(id) {
    return mapHistoryEntry(await WorkspaceDataService.ToggleHistoryPin(id));
  },

  clearHistory() {
    return WorkspaceDataService.ClearHistory();
  },

  async getSettings() {
    return mapSettings(await WorkspaceDataService.GetSettings());
  },

  async saveSettings(settings) {
    return mapSettings(
      await WorkspaceDataService.SaveSettings(toWailsSettings(settings)),
    );
  },

  async listAgentAudit(limit = 50) {
    return arr(await WorkspaceDataService.ListAgentAudit(limit)).map(mapAgentAuditEntry);
  },

  async listAgentSessions() {
    return arr(await WorkspaceDataService.ListAgentSessions()).map(mapAgentSession);
  },

  revealAgentHttpToken() {
    return WorkspaceDataService.RevealAgentHTTPToken();
  },

  async getAgentHttpStatus() {
    const status = await WorkspaceDataService.GetAgentHTTPStatus();

    return {
      running: status.running,
      address: status.address ?? '',
      error: status.error ?? '',
    };
  },

  testPostgresConnection(dsn) {
    return WorkspaceDataService.TestPostgresConnection(dsn);
  },

  async getSecretStorageStatus() {
    const status = await WorkspaceDataService.GetSecretStorageStatus();

    return { degraded: status.degraded, message: status.message ?? '' };
  },

  async listWorkspaceCookies() {
    return arr(await StreamService.ListWorkspaceCookies()).map(mapWorkspaceCookie);
  },

  async deleteWorkspaceCookie(domain, path, name) {
    await StreamService.DeleteWorkspaceCookie(domain, path, name);
  },

  async clearWorkspaceCookies() {
    await StreamService.ClearWorkspaceCookies();
  },

  async parseDeepLink(rawUri) {
    return mapDeepLink(await HostService.ParseDeepLink(rawUri));
  },

  async getAppInfo() {
    const info = await HostService.GetAppInfo();
    return { version: info.version, os: info.os, arch: info.arch };
  },

  async checkForUpdates(manual) {
    const s = await HostService.CheckForUpdates(manual);
    return {
      current: s.current,
      latest: s.latest ?? '',
      available: s.available,
      skipped: s.skipped ?? false,
      url: s.url ?? '',
      notes: s.notes ?? '',
    };
  },

  async openReleasePage() {
    await HostService.OpenReleasePage();
  },

  async consumePendingLaunchAction() {
    return mapLaunchAction(await HostService.ConsumePendingLaunchAction());
  },

  async listWorkspaces() {
    const res = await WorkspaceService.ListWorkspaces();
    return {
      activeId: res.activeId,
      profiles: arr(res.profiles).map((p) => ({
        id: p.id,
        name: p.name,
        color: p.color ?? '',
        createdAt: p.createdAt,
      })),
    };
  },

  async createWorkspace(name, color) {
    const p = await WorkspaceService.CreateWorkspace(name, color);
    return {
      id: p.id,
      name: p.name,
      color: p.color ?? '',
      createdAt: p.createdAt,
    };
  },

  async updateWorkspace(id, name, color) {
    const p = await WorkspaceService.UpdateWorkspace(id, name, color);
    return {
      id: p.id,
      name: p.name,
      color: p.color ?? '',
      createdAt: p.createdAt,
    };
  },

  async switchWorkspace(id) {
    return mapSnapshot(await WorkspaceService.SwitchWorkspace(id));
  },

  async deleteWorkspace(id) {
    await WorkspaceService.DeleteWorkspace(id);
  },
};

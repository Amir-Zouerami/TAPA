import { DEFAULT_AGENT_SETTINGS } from '@/shared/types/domain';
import type {
  ProxyMode,
  AccentPreset,
  UserSettings,
  AgentSession,
  AgentSettings,
  AgentAuditEntry,
} from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

import { arr } from './common';
import {
  THEME_TO_WAILS,
  themeFromWails,
  STORAGE_TO_WAILS,
  storageFromWails,
} from './enums';

const PROXY_TO_WAILS: Record<ProxyMode, DomainModels.ProxyMode> = {
  system: DomainModels.ProxyMode.ProxySystem,
  none: DomainModels.ProxyMode.ProxyNone,
  custom: DomainModels.ProxyMode.ProxyCustom,
};

function proxyModeFromWails(m: DomainModels.ProxyMode | undefined): ProxyMode {
  switch (m) {
    case DomainModels.ProxyMode.ProxyNone:
      return 'none';
    case DomainModels.ProxyMode.ProxyCustom:
      return 'custom';
    default:
      return 'system';
  }
}

const ACCENT_TO_WAILS: Record<AccentPreset, DomainModels.AccentPreset> = {
  blue: DomainModels.AccentPreset.AccentBlue,
  indigo: DomainModels.AccentPreset.AccentIndigo,
  flame: DomainModels.AccentPreset.AccentFlame,
  emerald: DomainModels.AccentPreset.AccentEmerald,
  ocean: DomainModels.AccentPreset.AccentOcean,
  berry: DomainModels.AccentPreset.AccentBerry,
};

function accentFromWails(a: DomainModels.AccentPreset | undefined): AccentPreset {
  switch (a) {
    case DomainModels.AccentPreset.AccentIndigo:
      return 'indigo';
    case DomainModels.AccentPreset.AccentFlame:
      return 'flame';
    case DomainModels.AccentPreset.AccentEmerald:
      return 'emerald';
    case DomainModels.AccentPreset.AccentOcean:
      return 'ocean';
    case DomainModels.AccentPreset.AccentBerry:
      return 'berry';
    default:
      return 'blue';
  }
}

export function mapAgentSession(s: DomainModels.AgentSession): AgentSession {
  return {
    id: s.id,
    clientName: s.clientName,
    transport: s.transport,
    connectedAt: s.connectedAt,
    lastCallAt: s.lastCallAt,
    calls: s.calls,
  };
}

function mapAgentSettings(
  a: DomainModels.AgentSettings | undefined,
): AgentSettings {
  if (!a) return DEFAULT_AGENT_SETTINGS;

  return {
    enabled: a.enabled,
    allowRead: a.allowRead,
    allowEdit: a.allowEdit,
    allowExecute: a.allowExecute,
    allowSecrets: a.allowSecrets,
    httpEnabled: a.httpEnabled ?? false,
    httpPort: a.httpPort && a.httpPort > 0 ? a.httpPort : 18741,
    httpToken: a.httpToken ?? '',
  };
}

export function mapAgentAuditEntry(
  e: DomainModels.AgentAuditEntry,
): AgentAuditEntry {
  let scope: AgentAuditEntry['scope'] = 'read';
  switch (e.scope) {
    case DomainModels.AgentScope.AgentScopeEdit:
      scope = 'edit';
      break;
    case DomainModels.AgentScope.AgentScopeExecute:
      scope = 'execute';
      break;
    case DomainModels.AgentScope.AgentScopeSecrets:
      scope = 'secrets';
      break;
    default:
      scope = 'read';
  }

  let outcome: AgentAuditEntry['outcome'] = 'ok';
  switch (e.outcome) {
    case DomainModels.AgentOutcome.AgentOutcomeDenied:
      outcome = 'denied';
      break;
    case DomainModels.AgentOutcome.AgentOutcomeError:
      outcome = 'error';
      break;
    default:
      outcome = 'ok';
  }

  return {
    id: e.id,
    occurredAt: e.occurredAt,
    clientName: e.clientName,
    commandName: e.commandName,
    scope,
    summary: e.summary,
    outcome,
  };
}

export function mapSettings(s: DomainModels.UserSettings): UserSettings {
  return {
    theme: themeFromWails(s.theme),
    accent: accentFromWails(s.accent),
    editorThemeLight: s.editorThemeLight,
    editorThemeDark: s.editorThemeDark,
    uiFontSize: s.uiFontSize,
    editorFontSize: s.editorFontSize,
    maxHistory: s.maxHistory,
    defaultTimeoutMs: s.defaultTimeoutMs,
    verifySslDefault: s.verifySslDefault,
    followRedirects: s.followRedirects,
    maxRedirects: s.maxRedirects,
    checkForUpdates: s.checkForUpdates,
    storageBackend: storageFromWails(s.storageBackend),
    postgresDsn: s.postgresDsn,
    proxyMode: proxyModeFromWails(s.proxyMode),
    proxyUrl: s.proxyUrl,
    proxyBypass: s.proxyBypass,
    byobSyncUrl: s.byobSyncUrl,
    agent: mapAgentSettings(s.agent),
    keybindings: arr(s.keybindings).map((kb) => ({
      action: kb.action,
      label: kb.label,
      shortcut: kb.shortcut,
    })),
  };
}

export function toWailsSettings(s: UserSettings): DomainModels.UserSettings {
  const agent = s.agent ?? DEFAULT_AGENT_SETTINGS;

  return new DomainModels.UserSettings({
    theme: THEME_TO_WAILS[s.theme],
    accent: ACCENT_TO_WAILS[s.accent ?? 'blue'],
    editorThemeLight: s.editorThemeLight,
    editorThemeDark: s.editorThemeDark,
    uiFontSize: s.uiFontSize,
    editorFontSize: s.editorFontSize,
    maxHistory: s.maxHistory,
    defaultTimeoutMs: s.defaultTimeoutMs,
    verifySslDefault: s.verifySslDefault,
    followRedirects: s.followRedirects,
    maxRedirects: s.maxRedirects,
    checkForUpdates: s.checkForUpdates,
    storageBackend: STORAGE_TO_WAILS[s.storageBackend],
    postgresDsn: s.postgresDsn,
    proxyMode: PROXY_TO_WAILS[s.proxyMode ?? 'system'],
    proxyUrl: s.proxyUrl,
    proxyBypass: s.proxyBypass,
    byobSyncUrl: s.byobSyncUrl,
    agent: new DomainModels.AgentSettings({
      enabled: agent.enabled,
      allowRead: agent.allowRead,
      allowEdit: agent.allowEdit,
      allowExecute: agent.allowExecute,
      allowSecrets: agent.allowSecrets,
      httpEnabled: agent.httpEnabled ?? false,
      httpPort: agent.httpPort ?? 18741,
      httpToken: agent.httpToken ?? '',
    }),
    keybindings: s.keybindings.map(
      (kb) =>
        new DomainModels.Keybinding({
          action: kb.action,
          label: kb.label,
          shortcut: kb.shortcut,
        }),
    ),
  });
}

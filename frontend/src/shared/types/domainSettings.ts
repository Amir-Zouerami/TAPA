export type StorageBackend = 'sqlite' | 'postgres';
export type ThemeMode = 'light' | 'dark' | 'system';

/**
 * App-wide accent colour presets matching the Campfire Lantern 2.0 `data-accent` rules.
 */
export const ACCENT_PRESETS = [
  'blue',
  'indigo',
  'flame',
  'emerald',
  'ocean',
  'berry',
] as const;

export type AccentPreset = (typeof ACCENT_PRESETS)[number];
export type ProxyMode = 'system' | 'none' | 'custom';
export type SchematicaSyncMode = 'manual' | 'auto' | 'readonly';

export interface Keybinding {
  action: string;
  label: string;
  shortcut: string;
}

export type AgentScope = 'read' | 'edit' | 'execute' | 'secrets';
export type AgentOutcome = 'ok' | 'denied' | 'error';

/**
 * Policy controlling external MCP and CLI agent access. Defaults to read-only
 * with loopback streamable-HTTP off.
 */
export interface AgentSettings {
  enabled: boolean;
  allowRead: boolean;
  allowEdit: boolean;
  allowExecute: boolean;
  allowSecrets: boolean;
  httpEnabled?: boolean;
  httpPort?: number;
  httpToken?: string;
}

export const DEFAULT_AGENT_SETTINGS: AgentSettings = {
  enabled: true,
  allowRead: true,
  allowEdit: false,
  allowExecute: false,
  allowSecrets: false,
  httpEnabled: false,
  httpPort: 18741,
};

/** One live connected MCP/IPC client shown in Settings > Agents (MCP). */
export interface AgentSession {
  id: string;
  clientName: string;
  transport: string;
  connectedAt: string;
  lastCallAt: string;
  calls: number;
}

/** One recorded agent command attempt shown in Settings > Agents (MCP). */
export interface AgentAuditEntry {
  id: string;
  occurredAt: string;
  clientName: string;
  commandName: string;
  scope: AgentScope;
  summary: string;
  outcome: AgentOutcome;
}

export interface UserSettings {
  theme: ThemeMode;
  accent?: AccentPreset;
  editorThemeLight: string;
  editorThemeDark: string;
  uiFontSize: number;
  editorFontSize: number;
  maxHistory: number;
  defaultTimeoutMs: number;
  verifySslDefault: boolean;
  followRedirects: boolean;
  maxRedirects: number;
  storageBackend: StorageBackend;
  postgresDsn?: string;
  proxyMode?: ProxyMode;
  proxyUrl?: string;
  proxyBypass?: string;
  byobSyncUrl?: string;
  agent?: AgentSettings;
  keybindings: Keybinding[];
}

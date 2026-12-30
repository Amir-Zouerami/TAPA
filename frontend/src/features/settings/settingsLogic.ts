import type { UserSettings } from '@/shared/types/domain';

export interface NumericRange {
  min: number;
  max: number;
}

type NumericSettingKey =
  | 'uiFontSize'
  | 'maxHistory'
  | 'maxRedirects'
  | 'editorFontSize'
  | 'defaultTimeoutMs';

/** Accepted ranges; the UI clamps to these so a typo cannot lock users out. */
export const SETTING_RANGES: Record<NumericSettingKey, NumericRange> = {
  uiFontSize: { min: 11, max: 20 },
  editorFontSize: { min: 10, max: 24 },
  maxHistory: { min: 20, max: 10000 },
  defaultTimeoutMs: { min: 500, max: 300000 },
  maxRedirects: { min: 0, max: 50 },
};

/**
 * Parses free text into an integer within range. Empty or non-numeric text
 * falls back to the previous value rather than silently becoming zero.
 */
export function clampInput(
  text: string,
  range: NumericRange,
  fallback: number,
): number {
  const parsed = Number.parseInt(text, 10);

  if (Number.isNaN(parsed)) return fallback;

  return Math.min(range.max, Math.max(range.min, parsed));
}

/** Overlays untouched-field-preserving edits on top of the saved settings. */
export function applyEdits(
  saved: UserSettings,
  edits: Partial<UserSettings>,
): UserSettings {
  return { ...saved, ...edits };
}

/** Extracts a user-facing message from an unknown thrown value. */
export function errorMessage(err: unknown, fallback: string): string {
  return err instanceof Error ? err.message : fallback;
}

const SETTING_LABELS: Partial<Record<keyof UserSettings, string>> = {
  theme: 'Theme',
  accent: 'Accent colour',
  editorThemeLight: 'Editor theme (light)',
  editorThemeDark: 'Editor theme (dark)',
  uiFontSize: 'UI font size',
  editorFontSize: 'Editor font size',
  maxHistory: 'Max history entries',
  defaultTimeoutMs: 'Default timeout',
  verifySslDefault: 'Verify TLS certificates',
  followRedirects: 'Follow redirects',
  maxRedirects: 'Max redirects',
  checkForUpdates: 'Check for updates automatically',
  storageBackend: 'Storage backend',
  postgresDsn: 'PostgreSQL connection string',
  proxyMode: 'Proxy',
  proxyUrl: 'Proxy URL',
  proxyBypass: 'Proxy bypass list',
  byobSyncUrl: 'BYOB sync endpoint',
};

const AGENT_LABELS: Record<string, string> = {
  enabled: 'Agents: MCP server',
  allowRead: 'Agents: allow reading',
  allowEdit: 'Agents: allow editing',
  allowExecute: 'Agents: allow sending requests',
  allowSecrets: 'Agents: reveal secret values',
  httpEnabled: 'Agents: HTTP endpoint',
  httpPort: 'Agents: HTTP port',
};

export interface PendingSecrets {
  byobToken: string;
  clearByobToken: boolean;
  byobPassphrase: string;
  clearByobPassphrase: boolean;
}

const same = (a: unknown, b: unknown) =>
  JSON.stringify(a ?? null) === JSON.stringify(b ?? null);

/**
 * Names every setting the draft changes compared with what is saved, in the words
 * the Settings pages use. A field edited back to its saved value is not a change.
 */
export function describeSettingsChanges(
  saved: UserSettings,
  draft: UserSettings,
  secrets: PendingSecrets,
): string[] {
  const out: string[] = [];

  for (const [key, label] of Object.entries(SETTING_LABELS) as [
    keyof UserSettings,
    string,
  ][]) {
    if (!same(saved[key], draft[key])) out.push(label);
  }

  const a = (saved.agent ?? {}) as unknown as Record<string, unknown>;
  const b = (draft.agent ?? {}) as unknown as Record<string, unknown>;
  for (const [key, label] of Object.entries(AGENT_LABELS)) {
    if (!same(a[key], b[key])) out.push(label);
  }

  for (const kb of draft.keybindings) {
    const before = saved.keybindings.find((k) => k.action === kb.action);
    if (before?.shortcut !== kb.shortcut) out.push(`Shortcut: ${kb.label}`);
  }

  if (secrets.clearByobToken) out.push('BYOB sync token (will be cleared)');
  else if (secrets.byobToken.trim()) out.push('BYOB sync token');
  if (secrets.clearByobPassphrase) {
    out.push('BYOB encryption passphrase (will be cleared)');
  } else if (secrets.byobPassphrase.trim()) {
    out.push('BYOB encryption passphrase');
  }

  return out;
}

import type { Keybinding } from '@/shared/types/domain';

export type CommandScope =
  | 'global'
  | 'navigation'
  | 'workbench'
  | 'tabs'
  | 'environment'
  | 'help';

export interface CommandDefinition {
  id: string;
  label: string;
  defaultChord?: string;
  /** Alternative search terms matched by the command palette (e.g. "preferences" for Settings). */
  keywords: string;
  scope: CommandScope;
  /** Hide repetitive chords (like Alt+2..9) from the main command palette list. */
  hidden?: boolean;
}

/**
 * Single source of truth for TAPA's commands and VS Code-style default shortcuts.
 * Drives the command palette, hover tooltips, shortcut help dialog, Settings table,
 * and the capture-phase keydown handler.
 */
export const COMMAND_REGISTRY: readonly CommandDefinition[] = [
  {
    id: 'command_palette',
    label: 'Command Palette',
    defaultChord: 'Mod+P',
    keywords: 'search filter requests quick open jump',
    scope: 'global',
  },
  {
    id: 'command_palette_alt',
    label: 'Search or Run a Command',
    defaultChord: 'Mod+K',
    keywords: 'palette actions commands',
    scope: 'global',
    hidden: true,
  },
  {
    id: 'nav_collections',
    label: 'Go to Collections',
    defaultChord: 'Mod+1',
    keywords: 'requests workbench home tree',
    scope: 'navigation',
  },
  {
    id: 'nav_realtime',
    label: 'Go to Streams & Mock',
    defaultChord: 'Mod+2',
    keywords: 'websocket sse mqtt grpc realtime socketio mock proxy load test',
    scope: 'navigation',
  },
  {
    id: 'nav_environments',
    label: 'Go to Environments',
    defaultChord: 'Mod+3',
    keywords: 'variables env manage secrets',
    scope: 'navigation',
  },
  {
    id: 'manage_environments',
    label: 'Manage Environments',
    defaultChord: 'Mod+Shift+E',
    keywords: 'variables env edit secrets',
    scope: 'environment',
  },
  {
    id: 'nav_history',
    label: 'Go to History',
    defaultChord: 'Mod+4',
    keywords: 'past requests log',
    scope: 'navigation',
  },
  {
    id: 'nav_integrations',
    label: 'Go to OpenAPI & Sync',
    defaultChord: 'Mod+5',
    keywords: 'schematica import export postman curl byob contracts',
    scope: 'navigation',
  },
  {
    id: 'nav_settings',
    label: 'Open Settings',
    defaultChord: 'Mod+,',
    keywords: 'preferences options config theme accent appearance keybindings font',
    scope: 'navigation',
  },
  {
    id: 'nav_guide',
    label: 'Open Guide',
    defaultChord: 'F1',
    keywords: 'help docs documentation how to tapa object scripts',
    scope: 'help',
  },
  {
    id: 'shortcuts_help',
    label: 'Keyboard Shortcuts',
    defaultChord: 'Mod+/',
    keywords: 'help keys bindings hotkeys',
    scope: 'help',
  },
  {
    id: 'new_tab',
    label: 'New Request',
    defaultChord: 'Mod+N',
    keywords: 'create tab add blank',
    scope: 'tabs',
  },
  {
    id: 'close_tab',
    label: 'Close Tab',
    defaultChord: 'Mod+W',
    keywords: 'remove close',
    scope: 'tabs',
  },
  {
    id: 'reopen_tab',
    label: 'Reopen Closed Tab',
    defaultChord: 'Mod+Shift+T',
    keywords: 'undo close restore',
    scope: 'tabs',
  },
  {
    id: 'next_tab',
    label: 'Next Tab',
    defaultChord: 'Mod+Tab',
    keywords: 'switch forward',
    scope: 'tabs',
  },
  {
    id: 'prev_tab',
    label: 'Previous Tab',
    defaultChord: 'Mod+Shift+Tab',
    keywords: 'switch back',
    scope: 'tabs',
  },
  {
    id: 'send_request',
    label: 'Send Request',
    defaultChord: 'Mod+Enter',
    keywords: 'run execute go',
    scope: 'workbench',
  },
  {
    id: 'save_request',
    label: 'Save Request',
    defaultChord: 'Mod+S',
    keywords: 'persist write',
    scope: 'workbench',
  },
  {
    id: 'focus_url',
    label: 'Focus Address Bar',
    defaultChord: 'Mod+L',
    keywords: 'url endpoint location',
    scope: 'workbench',
  },
  {
    id: 'format_body',
    label: 'Format Request Body',
    defaultChord: 'Mod+Shift+F',
    keywords: 'prettify json xml',
    scope: 'workbench',
  },
  {
    id: 'toggle_zen',
    label: 'Toggle Sidebar / Focus Mode',
    defaultChord: 'Mod+B',
    keywords: 'zen hide show sidebar collapse',
    scope: 'global',
  },
  {
    id: 'toggle_theme',
    label: 'Toggle Light / Dark Theme',
    defaultChord: 'Mod+Shift+L',
    keywords: 'appearance dark light mode',
    scope: 'global',
  },
  {
    id: 'export_environments',
    label: 'Export Environments',
    defaultChord: 'Mod+Shift+X',
    keywords: 'download save env variables secrets',
    scope: 'environment',
  },
  {
    id: 'select_environment',
    label: 'Select Environment',
    defaultChord: 'Mod+E',
    keywords: 'env dropdown switch choose environment',
    scope: 'global',
  },
  {
    id: 'switch_workspace',
    label: 'Switch Workspace',
    defaultChord: 'Mod+Alt+O',
    keywords: 'project change workspace',
    scope: 'global',
  },
  {
    id: 'new_workspace',
    label: 'New Workspace',
    keywords: 'project create add workspace',
    scope: 'global',
  },
  {
    id: 'focus_next_zone',
    label: 'Cycle Focus Zone',
    defaultChord: 'F6',
    keywords: 'accessibility keyboard region pane',
    scope: 'global',
  },
  {
    id: 'replay_welcome',
    label: 'Replay Welcome Tour',
    keywords: 'help tutorial onboarding guide tappy',
    scope: 'help',
  },
];

/**
 * Resolves the effective shortcut chord for a command ID, preferring user
 * overrides from Settings over the registry default.
 */
export function resolveChord(
  commandId: string,
  userBindings?: readonly Keybinding[],
): string {
  const override = userBindings?.find((k) => k.action === commandId)?.shortcut;

  if (override && override.trim().length > 0) return override.trim();

  const def = COMMAND_REGISTRY.find((c) => c.id === commandId);

  return def?.defaultChord ?? '';
}

/**
 * Formats a chord string (e.g. `Mod+Shift+E`) for human-readable keycaps.
 */
export function formatChord(chord: string): string {
  if (!chord) return '';

  const isMac =
    typeof navigator !== 'undefined' &&
    /mac/i.test(navigator.platform || navigator.userAgent);

  return chord
    .split('+')
    .map((part) => {
      if (part === 'Mod') return isMac ? '⌘' : 'Ctrl';
      if (part === 'Alt') return isMac ? '⌥' : 'Alt';
      if (part === 'Shift') return isMac ? '⇧' : 'Shift';
      if (part === 'Enter') return '↵';
      return part;
    })
    .join(' ');
}

/**
 * True when an event targets a standard editing surface where plain typing and
 * clipboard/undo shortcuts must keep working.
 */
export function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;

  const tag = target.tagName;

  return (
    tag === 'INPUT' ||
    tag === 'TEXTAREA' ||
    tag === 'SELECT' ||
    target.isContentEditable
  );
}

/**
 * True when an event is a standard text-editing chord (copy, paste, cut, select all,
 * undo, redo) that should pass through inside editable fields.
 */
export function isStandardEditChord(e: KeyboardEvent): boolean {
  if (!(e.ctrlKey || e.metaKey) || e.altKey) return false;

  const key = e.key.toLowerCase();

  return (
    key === 'c' ||
    key === 'v' ||
    key === 'x' ||
    key === 'a' ||
    key === 'z' ||
    key === 'y'
  );
}

/**
 * True when a keyboard event should be prevented from triggering browser or
 * webview defaults (reload, find, print, zoom, new window, bare Alt menu, F-keys).
 */
export function shouldSuppressBrowserDefault(
  e: KeyboardEvent,
  inMonaco: boolean,
  inEditable: boolean,
): boolean {
  const key = e.key.toLowerCase();
  const mod = e.ctrlKey || e.metaKey;

  // Allow F12 only in development builds.
  if (e.key === 'F12') {
    return !import.meta.env.DEV;
  }

  // Suppress function keys that trigger browser help, find, reload, caret browsing, or fullscreen.
  if (
    e.key === 'F1' ||
    e.key === 'F3' ||
    e.key === 'F5' ||
    e.key === 'F6' ||
    e.key === 'F7'
  ) {
    return true;
  }

  // Bare Alt key activates OS/webview menu focus on Windows/Linux.
  if (e.key === 'Alt' && !mod && !e.shiftKey) {
    return true;
  }

  if (!mod) return false;

  // Never block clipboard/undo inside editable fields.
  if ((inEditable || inMonaco) && isStandardEditChord(e)) {
    return false;
  }

  // Reload, print, save page, view source, open file, new window, close/new tab, zoom.
  if (
    key === 'r' ||
    key === 'p' ||
    key === 's' ||
    key === 'o' ||
    key === 'u' ||
    key === 'w' ||
    key === 'n' ||
    key === 't' ||
    key === '=' ||
    key === '+' ||
    key === '-' ||
    key === '0'
  ) {
    return true;
  }

  // Allow Monaco's built-in Find widget when focused inside the editor.
  if ((key === 'f' || key === 'g' || key === 'h') && !inMonaco) {
    return true;
  }

  // Ctrl+Shift+N / Ctrl+Shift+R / Ctrl+Shift+I (outside dev).
  if (e.shiftKey && (key === 'n' || key === 'r')) {
    return true;
  }
  if (e.shiftKey && (key === 'i' || key === 'j')) {
    return !import.meta.env.DEV;
  }

  return false;
}

/**
 * Matches a `KeyboardEvent` against a normalized chord like `Mod+Shift+E`, `F1`,
 * `Alt+3`, or `Mod+,`. Handles `e.code` for digits so Shift/Alt layouts behave consistently.
 */
export function matchesKeyChord(e: KeyboardEvent, chord: string): boolean {
  if (!chord) return false;

  const parts = chord.split('+').map((p) => p.trim().toLowerCase());
  const key = parts[parts.length - 1] ?? '';
  const needMod = parts.includes('mod') || parts.includes('ctrl');
  const needShift = parts.includes('shift');
  const needAlt = parts.includes('alt');

  if ((e.ctrlKey || e.metaKey) !== needMod) return false;
  if (e.shiftKey !== needShift) return false;
  if (e.altKey !== needAlt) return false;

  const eventKey = e.key.toLowerCase();

  if (key.length === 1 && key >= '0' && key <= '9') {
    return e.code === `Digit${key}` || eventKey === key;
  }

  if (key === 'enter') return eventKey === 'enter';
  if (key === 'tab') return eventKey === 'tab';
  if (key === ',') return eventKey === ',' || e.code === 'Comma';
  if (key === '/') return eventKey === '/' || e.code === 'Slash';

  return eventKey === key;
}

/**
 * Turns a key press into a stored chord such as `Mod+Shift+E`, or '' while only
 * modifier keys are down. The inverse of `matchesKeyChord`.
 */
export function chordFromEvent(e: KeyboardEvent): string {
  if (['Control', 'Shift', 'Alt', 'Meta'].includes(e.key)) return '';

  const parts: string[] = [];
  if (e.ctrlKey || e.metaKey) parts.push('Mod');
  if (e.altKey) parts.push('Alt');
  if (e.shiftKey) parts.push('Shift');

  let key = e.key;
  if (e.code.startsWith('Digit')) key = e.code.slice(5);
  else if (key.length === 1) key = key.toUpperCase();
  else if (key === ' ') key = 'Space';
  parts.push(key);

  return parts.join('+');
}

import type { ThemeRegistrationRaw } from 'shiki/core';

/**
 * Glue between the Shiki grammars and Monaco, with the Lantern themes.
 *
 * Shiki understands every language we show, but Monaco colours code with its own theme format.
 * Instead of mapping Shiki's colours back to scope names (which gets ambiguous when two scopes
 * share a colour), each token is handed to Monaco under its own TextMate scope, and the theme
 * rules do the colouring. Switching between light and dark then only swaps the rules.
 */

export interface MonacoRule {
  token: string;
  foreground?: string;
  fontStyle?: string;
}

export interface MonacoThemeData {
  base: 'vs' | 'vs-dark';
  inherit: false;
  colors: Record<string, string>;
  rules: MonacoRule[];
}

function hex(color: string | undefined): string | undefined {
  if (!color) return undefined;

  return color.startsWith('#') ? color.slice(1).toLowerCase() : color.toLowerCase();
}

/** Converts a Shiki/TextMate theme into the data `monaco.editor.defineTheme` takes. */
export function toMonacoTheme(theme: ThemeRegistrationRaw): MonacoThemeData {
  const rules: MonacoRule[] = [];

  for (const entry of theme.settings) {
    const { foreground, fontStyle } = entry.settings;
    const scopes = Array.isArray(entry.scope) ? entry.scope : entry.scope ? [entry.scope] : [];

    if (scopes.length === 0 || (!foreground && !fontStyle)) continue;

    for (const token of scopes) {
      rules.push({ token, foreground: hex(foreground), fontStyle });
    }
  }

  const colors: Record<string, string> = {};
  for (const [key, value] of Object.entries(theme.colors ?? {})) {
    colors[key] = value.startsWith('#') ? value : `#${value}`;
  }

  return { base: theme.type === 'light' ? 'vs' : 'vs-dark', inherit: false, colors, rules };
}

/** The scopes the theme has rules for (both Lantern themes share the same set). */
export function ruleScopes(theme: ThemeRegistrationRaw): Set<string> {
  const out = new Set<string>();

  for (const entry of theme.settings) {
    const scopes = Array.isArray(entry.scope) ? entry.scope : entry.scope ? [entry.scope] : [];

    scopes.forEach((s) => out.add(s));
  }

  return out;
}

/**
 * The scope to hand to Monaco for a token: the innermost scope that the theme colours, either
 * itself or through a shorter prefix (`entity.name.function.js` is coloured by the
 * `entity.name.function` rule). Empty when nothing applies, which Monaco draws in the
 * default colour.
 */
export function pickScope(scopes: readonly string[], known: ReadonlySet<string>): string {
  for (let i = scopes.length - 1; i >= 0; i--) {
    const parts = (scopes[i] ?? '').split('.');

    for (let n = parts.length; n >= 1; n--) {
      if (known.has(parts.slice(0, n).join('.'))) return scopes[i] ?? '';
    }
  }

  return '';
}

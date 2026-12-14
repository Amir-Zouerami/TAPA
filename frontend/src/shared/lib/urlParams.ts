import { newId } from '@/shared/lib/ids';
import type { KeyValue } from '@/shared/types/domain';

/**
 * Parses URL query string changes into the structured QueryParams table while
 * preserving disabled rows so toggling a row off and editing the URL doesn't lose drafts.
 */
export function syncUrlToQueryParams(
  rawUrl: string,
  existingParams: KeyValue[],
): KeyValue[] {
  const qIndex = rawUrl.indexOf('?');
  const disabledRows = existingParams.filter((p) => !p.enabled);
  if (qIndex === -1) {
    return disabledRows;
  }

  const queryPart = rawUrl.slice(qIndex + 1).split('#')[0] ?? '';
  if (queryPart === '') {
    return disabledRows;
  }

  const existingEnabled = existingParams.filter((p) => p.enabled);
  const nextEnabled: KeyValue[] = [];
  const pairs = queryPart.split('&');

  pairs.forEach((pair, idx) => {
    const eqIdx = pair.indexOf('=');
    const rawKey = eqIdx === -1 ? pair : pair.slice(0, eqIdx);
    const rawVal = eqIdx === -1 ? '' : pair.slice(eqIdx + 1);
    const key = safeDecode(rawKey);
    const value = safeDecode(rawVal);
    const reused = existingEnabled[idx];
    nextEnabled.push({
      id: reused ? reused.id : newId('qp'),
      key,
      value,
      enabled: true,
      description: reused?.description,
      isSecret: reused?.isSecret,
    });
  });

  return [...nextEnabled, ...disabledRows];
}

/**
 * Rebuilds the URL's query string from enabled QueryParams rows while preserving
 * `{{variable}}` placeholders and URL fragments.
 */
export function syncQueryParamsToUrl(
  rawUrl: string,
  params: KeyValue[],
): string {
  const hashIndex = rawUrl.indexOf('#');
  const fragment = hashIndex === -1 ? '' : rawUrl.slice(hashIndex);
  const withoutHash = hashIndex === -1 ? rawUrl : rawUrl.slice(0, hashIndex);
  const qIndex = withoutHash.indexOf('?');
  const baseUrl = qIndex === -1 ? withoutHash : withoutHash.slice(0, qIndex);

  const enabled = params.filter((p) => p.enabled && p.key.trim() !== '');
  if (enabled.length === 0) {
    return `${baseUrl}${fragment}`;
  }

  const query = enabled
    .map(
      (p) => `${encodePreservingVars(p.key)}=${encodePreservingVars(p.value)}`,
    )
    .join('&');
  return `${baseUrl}?${query}${fragment}`;
}

/**
 * Automatically extracts `:param` and `{param}` path parameters (ignoring `{{var}}` tokens)
 * and merges them with any existing path parameter values.
 */
export function detectPathParams(
  rawUrl: string,
  existing: KeyValue[],
): KeyValue[] {
  const withoutHash = rawUrl.split('#')[0] ?? '';
  const pathOnly = (withoutHash.split('?')[0] ?? '').replace(
    /^[a-zA-Z]+:\/\/[^/]*/,
    '',
  );
  const detected: string[] = [];
  const seen = new Set<string>();

  // Match {param} excluding {{var}}
  for (const m of pathOnly.matchAll(/(?<!\{)\{([^{}]+)\}(?!\})/g)) {
    const name = m[1]?.trim();
    if (name && !seen.has(name)) {
      seen.add(name);
      detected.push(name);
    }
  }
  // Match :param segments
  for (const m of pathOnly.matchAll(/\/:([A-Za-z0-9_]+)/g)) {
    const name = m[1]?.trim();
    if (name && !seen.has(name)) {
      seen.add(name);
      detected.push(name);
    }
  }

  if (detected.length === 0) {
    return [];
  }

  const byKey = new Map(existing.map((p) => [p.key, p]));
  return detected.map(
    (name) =>
      byKey.get(name) ?? {
        id: newId('pp'),
        key: name,
        value: '',
        enabled: true,
      },
  );
}

const MOD_ALIASES = new Set(['mod']);
const CTRL_ALIASES = new Set(['ctrl', 'control']);
const META_ALIASES = new Set(['cmd', 'command', 'meta', 'super']);

/**
 * Whether the pressed physical key matches the chord's key token. `event.code`
 * is consulted as well as `event.key` because `Shift+1` reports `!` and
 * `Alt+L` on macOS reports a dead-key character, while the code stays stable.
 */
function matchesKeyToken(event: KeyboardEvent, token: string): boolean {
  if (event.key.toLowerCase() === token) return true;

  if (token.length === 1 && /[a-z]/.test(token)) {
    return event.code === `Key${token.toUpperCase()}`;
  }

  if (token.length === 1 && /\d/.test(token)) {
    return event.code === `Digit${token}` || event.code === `Numpad${token}`;
  }

  return false;
}

/**
 * Matches a KeyboardEvent against user-configured shortcut chords such as
 * `Mod+Enter`, `Mod+Shift+F`, or `Ctrl+S`. `Mod` means Ctrl or Cmd; explicit
 * `Ctrl`/`Cmd`/`Meta` aliases require exactly that modifier. Extra modifiers
 * never match, so `Mod+S` does not fire on `Mod+Shift+S`.
 */
export function matchesShortcut(
  event: KeyboardEvent,
  shortcut: string,
): boolean {
  const parts = shortcut
    .split('+')
    .map((p) => p.trim().toLowerCase())
    .filter(Boolean);
  if (parts.length === 0) return false;

  const keyToken = parts[parts.length - 1] ?? '';
  const modifiers = parts.slice(0, -1);
  const has = (names: Set<string>) => modifiers.some((m) => names.has(m));

  const needsMod = has(MOD_ALIASES);
  const needsCtrl = has(CTRL_ALIASES);
  const needsMeta = has(META_ALIASES);
  const needsShift = modifiers.includes('shift');
  const needsAlt = modifiers.includes('alt') || modifiers.includes('option');

  const modifiersMatch = needsMod
    ? event.metaKey || event.ctrlKey
    : event.ctrlKey === needsCtrl && event.metaKey === needsMeta;

  if (!modifiersMatch) return false;
  if (event.shiftKey !== needsShift) return false;
  if (event.altKey !== needsAlt) return false;

  return matchesKeyToken(event, keyToken);
}

function safeDecode(input: string): string {
  try {
    return decodeURIComponent(input);
  } catch {
    return input;
  }
}

function encodePreservingVars(input: string): string {
  // Encode literal delimiters outside {{var}} placeholders so "&" or "=" cannot inject query pairs.
  return input
    .split(/(\{\{[^}]+\}\})/g)
    .map((segment) =>
      segment.startsWith('{{') && segment.endsWith('}}')
        ? segment
        : encodeQueryComponent(segment),
    )
    .join('');
}

/**
 * Encodes only the characters that would change query structure or are not valid raw
 * (`& = # % +`-free, whitespace, non-ASCII), leaving `, / : @ ; +` readable so editing one
 * row does not rewrite every other parameter into a different-looking (and for `+`,
 * differently-decoded) string.
 */
function encodeQueryComponent(segment: string): string {
  return encodeURIComponent(segment).replace(
    /%(2C|2F|3A|40|3B|2B)/gi,
    (_m, hex: string) => decodeURIComponent(`%${hex}`),
  );
}

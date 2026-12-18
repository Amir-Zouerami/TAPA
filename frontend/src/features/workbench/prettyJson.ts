import { PRETTY_JSON_MAX_CHARS } from './constants';

/**
 * Re-indents JSON for display. Large payloads and payloads with integers
 * beyond 2^53 are returned verbatim, because JSON.parse would drop digits.
 */
export function tryPrettyJson(raw: string): string {
  if (raw.length > PRETTY_JSON_MAX_CHARS) return raw;
  if (/\d{16,}/.test(raw)) return raw;

  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

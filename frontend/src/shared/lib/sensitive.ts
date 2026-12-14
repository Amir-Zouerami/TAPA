/** Replacement for a redacted secret value; matches the backend's marker. */
export const REDACTED = '***REDACTED***';

const EXACT_NAMES = new Set([
  'authorization',
  'proxy_authorization',
  'cookie',
  'set_cookie',
  'www_authenticate',
  'key',
  'sig',
  'pass',
  'pwd',
  'auth',
  'code',
  'otp',
  'pin',
]);

const NAME_FRAGMENTS = [
  'token',
  'secret',
  'passw',
  'passwd',
  'apikey',
  'api_key',
  'accesskey',
  'access_key',
  'privatekey',
  'private_key',
  'credential',
  'signature',
  'session',
  'jwt',
  'bearer',
  'csrf',
  'xsrf',
  'otp_',
  '_otp',
];

function normalize(name: string): string {
  return name.trim().toLowerCase().replace(/[-. ]/g, '_');
}

/**
 * True when a header, query, form-field or JSON key name looks credential-bearing. This is a
 * line-for-line mirror of the backend rule (`httpx/sensitive`), so what the UI keeps out of
 * browser storage matches what the backend keeps out of history and exports. Matching is by
 * name only and errs on the side of redacting.
 */
export function isSensitiveName(name: string): boolean {
  const n = normalize(name);

  if (n === '') return false;
  if (EXACT_NAMES.has(n)) return true;
  if (NAME_FRAGMENTS.some((fragment) => n.includes(fragment))) return true;
  if (n.endsWith('_key') || n.endsWith('_auth') || n.startsWith('auth_')) {
    return true;
  }

  return n.includes('auth') && !n.includes('author');
}

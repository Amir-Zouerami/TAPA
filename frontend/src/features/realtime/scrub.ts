import type { KeyValue } from '@/shared/types/domain';

import { REDACTED_VALUE } from './constants';

const SENSITIVE_HEADERS = new Set([
  'authorization',
  'proxy-authorization',
  'cookie',
  'set-cookie',
  'x-api-key',
  'x-auth-token',
]);

/**
 * Replaces credential-bearing header values so captured traffic opened as a
 * request does not persist raw tokens or cookies.
 */
export function scrubCapturedHeaders(headers: KeyValue[]): KeyValue[] {
  return headers.map((h) =>
    SENSITIVE_HEADERS.has(h.key.trim().toLowerCase())
      ? { ...h, value: REDACTED_VALUE }
      : h,
  );
}

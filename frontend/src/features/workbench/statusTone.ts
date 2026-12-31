import type { Tone } from '@/shared/ui/toneStyles';

/**
 * Maps an HTTP status code to a display tone. Code 0 means the transport
 * failed before any response arrived, so it must not look like success.
 */
export function statusTone(code: number): Tone {
  if (code === 0 || code >= 400) return 'danger';
  if (code >= 300) return 'warn';
  if (code >= 200) return 'ok';

  return 'info';
}

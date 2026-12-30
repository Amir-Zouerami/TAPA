/**
 * Shared semantic tone class maps for text and alert boxes across features.
 * Uses design tokens so both dark and light themes preserve exact contrast.
 */
export type Tone = 'ok' | 'warn' | 'danger' | 'info' | 'neutral';

export const toneText: Record<Tone, string> = {
  ok: 'text-ok-ink',
  warn: 'text-warn-ink',
  danger: 'text-danger-ink',
  info: 'text-info-ink',
  neutral: 'text-muted',
};

export const toneBox: Record<Tone, string> = {
  ok: 'border-ok/40 bg-ok-soft text-ok-ink',
  warn: 'border-warn/40 bg-warn-soft text-warn-ink',
  danger: 'border-danger/40 bg-danger-soft text-danger-ink',
  info: 'border-info/40 bg-info-soft text-info-ink',
  neutral: 'border-line bg-sunken text-muted',
};

/** Colours a numeric HTTP status by class; 0 is a transport failure. */
export function statusToneClass(status: number): string {
  if (status === 0 || status >= 400) return toneText.danger;
  if (status >= 300) return toneText.warn;
  if (status >= 200) return toneText.ok;

  return toneText.info;
}

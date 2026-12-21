/**
 * Shared Tailwind class strings for the realtime panels. Colours come from the
 * design tokens (via CSS variables) so both themes keep readable contrast.
 */

export const inputClass =
  'rounded border border-line bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink outline-none focus:border-accent focus-visible:ring-2 focus-visible:ring-accent/40';

export const primaryButtonClass =
  'inline-flex items-center justify-center gap-1.5 rounded-md bg-accent px-3.5 py-1.5 text-xs font-semibold text-white focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none disabled:opacity-40';

export const dangerButtonClass =
  'inline-flex items-center justify-center gap-1.5 rounded-md bg-danger px-3.5 py-1.5 text-xs font-semibold text-white focus-visible:ring-2 focus-visible:ring-danger/40 focus-visible:outline-none disabled:opacity-40';

export const secondaryButtonClass =
  'inline-flex items-center justify-center gap-1.5 rounded-md border border-line bg-sunken px-3 py-1.5 text-xs font-medium text-ink hover:border-accent focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none disabled:opacity-40';

export const errorBoxClass =
  'rounded border border-danger/40 bg-danger-soft px-2.5 py-1.5 text-danger-ink';

export const warnBoxClass =
  'rounded border border-warn/40 bg-warn-soft px-2.5 py-1.5 text-warn-ink';

export const cardClass =
  'rounded-lg border border-line bg-surface';

export const okTextClass = 'text-ok-ink';
export const warnTextClass = 'text-warn-ink';
export const dangerTextClass = 'text-danger-ink';
export const infoTextClass = 'text-info-ink';

/** Colours a numeric HTTP status by class; 0 is a transport failure. */
export function statusToneClass(status: number): string {
  if (status === 0 || status >= 400) return dangerTextClass;
  if (status >= 300) return warnTextClass;
  if (status >= 200) return okTextClass;

  return infoTextClass;
}

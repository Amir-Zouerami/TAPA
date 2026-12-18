/**
 * Shared Tailwind class strings for the workbench using Campfire Lantern 2.0
 * tokens so both dark and light modes keep crisp contrast and flat hierarchy.
 */
export const focusRing =
  'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';

export const fieldClass = `rounded-lg border border-transparent bg-sunken px-3 py-1.5 font-mono text-ink outline-none transition-colors focus:border-accent/60 focus:bg-[color-mix(in_srgb,var(--cl-accent)_7%,transparent)] ${focusRing}`;

export const buttonSecondary = `inline-flex h-[30px] items-center gap-1.5 rounded-[9px] border border-line-strong px-2.5 text-[12px] font-semibold text-ink transition-colors hover:bg-sunken disabled:opacity-50 ${focusRing}`;

export const buttonPrimary = `inline-flex h-[38px] items-center gap-2 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-extrabold text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-all hover:brightness-110 active:translate-y-0 disabled:opacity-50 ${focusRing}`;

export const buttonDanger = `inline-flex h-[38px] items-center gap-1.5 rounded-[9px] border border-danger/50 bg-danger-soft px-4 text-[13px] font-bold text-danger-ink transition-colors hover:bg-danger/20 disabled:opacity-50 ${focusRing}`;

export const sectionHeading =
  'mb-1.5 text-[10.5px] font-bold tracking-[0.08em] text-muted uppercase';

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

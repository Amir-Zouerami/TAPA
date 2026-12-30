/** Shared Lantern 2.0 flat control styling with visible accent focus treatment. */
export const INPUT_CLASS =
  'h-9 rounded-lg border border-transparent bg-sunken px-3 text-[13px] text-ink outline-none transition-colors focus:border-accent/60 focus:bg-[color-mix(in_srgb,var(--cl-accent)_7%,transparent)]';

export const MONO_INPUT_CLASS = `${INPUT_CLASS} font-mono`;

/** Flat section wrapper — no card border or tinted box, space does the work. */
export const SECTION_CLASS = 'py-3';

export const LABEL_CLASS = 'text-[12.5px] font-semibold text-muted';

export const SECONDARY_BUTTON_CLASS =
  'inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-[9px] border border-line-strong px-3.5 text-[12.5px] font-semibold whitespace-nowrap text-ink transition-colors hover:bg-sunken focus-visible:outline-none';

export const DANGER_TOGGLE_ON_CLASS =
  'inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-[9px] border border-danger/50 bg-danger-soft px-3.5 text-[12.5px] font-semibold whitespace-nowrap text-danger-ink focus-visible:outline-none';

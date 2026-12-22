/** Shared class strings so every control in this feature looks and focuses alike. */
export const FOCUS_RING =
  'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';

export const PRIMARY_BUTTON = `rounded-md bg-accent px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS_RING}`;

export const SECONDARY_BUTTON = `rounded border border-line bg-sunken px-2.5 py-1 text-xs text-ink hover:border-accent disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS_RING}`;

export const CHIP_BUTTON = `rounded border border-line bg-canvas px-2 py-0.5 text-muted hover:border-accent hover:text-ink disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS_RING}`;

export const TEXT_INPUT = `rounded-md border border-line bg-canvas px-3 py-1.5 text-xs text-ink focus:border-accent ${FOCUS_RING}`;

export const TEXT_AREA = `w-full rounded-md border border-line bg-canvas p-2 font-mono text-xs text-ink focus:border-accent ${FOCUS_RING}`;

export const SECTION_CARD =
  'rounded-lg border border-line bg-surface p-4';

export const WARN_TEXT = 'text-warn-ink';

export const OK_TEXT = 'text-ok-ink';

export const DANGER_HOVER = 'hover:text-danger-ink';

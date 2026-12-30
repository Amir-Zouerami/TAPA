import { btn } from '@/shared/ui/buttonStyles';

/** Shared class strings so every control in this feature looks and focuses alike. */
export const FOCUS_RING =
  'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';

export const PRIMARY_BUTTON = btn.primarySm;

export const SECONDARY_BUTTON = btn.secondarySm;

export const CHIP_BUTTON = btn.secondarySm;

export const TEXT_INPUT = `h-9 rounded-lg border border-transparent bg-sunken px-3 text-[13px] text-ink focus:border-accent/60 ${FOCUS_RING}`;

export const TEXT_AREA = `w-full rounded-md border border-line bg-canvas p-2 font-mono text-xs text-ink focus:border-accent ${FOCUS_RING}`;

export const SECTION_CARD =
  'rounded-lg border border-line bg-surface p-4';

export const WARN_TEXT = 'text-warn-ink';

export const OK_TEXT = 'text-ok-ink';

export const DANGER_HOVER = 'hover:text-danger-ink';

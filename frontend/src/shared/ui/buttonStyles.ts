/**
 * The button set for the whole app, after the Campfire Lantern `.btn` family:
 * one height per size, one radius, one weight. Use these instead of writing
 * padding and radius by hand, so every button lines up with its neighbours.
 *
 *   regular 36px  – dialogs and page-level actions
 *   small   30px  – panels, toolbars, table headers
 */
const FOCUS =
  'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';
const BASE = `inline-flex shrink-0 items-center justify-center gap-1.5 rounded-[9px] font-bold whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${FOCUS}`;

const REGULAR = 'h-9 px-4 text-[13px]';
const SMALL = 'h-[30px] px-3 text-[12px]';

const SECONDARY = 'border border-line-strong text-ink hover:bg-sunken';
const PRIMARY =
  'border-0 bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] hover:brightness-110 transition-[filter]';
const DANGER = 'border border-danger/45 text-danger-ink hover:bg-danger-soft';
const GHOST =
  'border border-transparent text-muted hover:text-ink hover:bg-sunken';

export const btn = {
  secondary: `${BASE} ${REGULAR} ${SECONDARY}`,
  primary: `${BASE} ${REGULAR} ${PRIMARY}`,
  danger: `${BASE} ${REGULAR} ${DANGER}`,
  ghost: `${BASE} ${REGULAR} ${GHOST}`,
  secondarySm: `${BASE} ${SMALL} ${SECONDARY}`,
  primarySm: `${BASE} ${SMALL} ${PRIMARY}`,
  dangerSm: `${BASE} ${SMALL} ${DANGER}`,
  ghostSm: `${BASE} ${SMALL} ${GHOST}`,
  /** Square icon-only button, 30px. */
  iconSm: `${BASE} h-[30px] w-[30px] ${GHOST}`,
} as const;

/** A pill in a row of choices (view modes, targets); `active` marks the chosen one. */
export function chip(active: boolean): string {
  return `inline-flex h-7 shrink-0 items-center rounded-lg px-2.5 text-[12px] whitespace-nowrap transition-colors ${FOCUS} ${
    active
      ? 'bg-accent-soft font-bold text-accent-ink'
      : 'font-semibold text-muted hover:bg-sunken hover:text-ink'
  }`;
}

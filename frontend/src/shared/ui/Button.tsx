import { Loader2 } from 'lucide-react';
import { forwardRef, type ReactNode, type ButtonHTMLAttributes } from 'react';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'md' | 'sm';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  leadingIcon?: ReactNode;
}

export interface IconButtonProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'aria-label'
> {
  'aria-label': string;
  size?: ButtonSize;
}

/**
 * A pill in a row of choices. `pressed` marks the chosen one. When the pills are tabs
 * (`role="tab"`) it reports `aria-selected` instead of `aria-pressed`, as tabs should.
 */
export interface ChipProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'aria-pressed' | 'aria-selected'
> {
  pressed: boolean;
  /** Draws a border around the pill (used for colour swatch pickers). */
  outlined?: boolean;
}

const FOCUS =
  'focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent';

const BASE = `inline-flex shrink-0 items-center justify-center gap-1.5 rounded-[9px] font-bold whitespace-nowrap disabled:cursor-not-allowed disabled:opacity-45 ${FOCUS}`;

const SIZE_CLASS: Record<ButtonSize, string> = {
  md: 'h-[38px] px-4 text-[13px]',
  sm: 'h-[30px] px-3 text-[12px]',
};

const ICON_SIZE_CLASS: Record<ButtonSize, string> = {
  md: 'h-[38px] w-[38px]',
  sm: 'h-[30px] w-[30px]',
};

const VARIANT_CLASS: Record<ButtonVariant, string> = {
  primary:
    'border-0 bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-[filter] enabled:hover:brightness-110',
  secondary:
    'border border-line-strong text-ink transition-colors enabled:hover:bg-sunken',
  danger:
    'border border-danger/50 bg-danger-soft text-danger-ink transition-colors enabled:hover:bg-danger/20',
  ghost:
    'border border-transparent text-muted transition-colors enabled:hover:bg-sunken enabled:hover:text-ink',
};

function joinClasses(...parts: Array<string | undefined | false>): string {
  return parts.filter(Boolean).join(' ');
}

/**
 * The class list of a Button. Exported for elements that must look like one but cannot be a
 * `<button>` (a `<label>` that wraps a file input, for instance), so the look has a single source.
 */
export function buttonClassName(
  variant: ButtonVariant = 'secondary',
  size: ButtonSize = 'md',
  extra?: string,
): string {
  return joinClasses(BASE, SIZE_CLASS[size], VARIANT_CLASS[variant], extra);
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  function Button(
    {
      children,
      className,
      disabled,
      leadingIcon,
      loading = false,
      size = 'md',
      type = 'button',
      variant = 'secondary',
      ...rest
    },
    ref,
  ) {
    const isDisabled = disabled || loading;
    return (
      <button
        {...rest}
        ref={ref}
        aria-busy={loading || undefined}
        className={buttonClassName(variant, size, className)}
        disabled={isDisabled}
        type={type}
      >
        {loading ? (
          <Loader2
            aria-hidden="true"
            className={
              size === 'sm'
                ? 'h-3.5 w-3.5 shrink-0 animate-spin'
                : 'h-4 w-4 shrink-0 animate-spin'
            }
          />
        ) : (
          leadingIcon
        )}
        {children}
      </button>
    );
  },
);

export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(
  function IconButton(
    { children, className, size = 'md', type = 'button', ...rest },
    ref,
  ) {
    return (
      <button
        {...rest}
        ref={ref}
        className={joinClasses(
          BASE,
          ICON_SIZE_CLASS[size],
          VARIANT_CLASS.ghost,
          className,
        )}
        type={type}
      >
        {children}
      </button>
    );
  },
);

export const Chip = forwardRef<HTMLButtonElement, ChipProps>(function Chip(
  { children, className, outlined = false, pressed, type = 'button', ...rest },
  ref,
) {
  const isTab = rest.role === 'tab';

  return (
    <button
      {...rest}
      ref={ref}
      aria-pressed={isTab ? undefined : pressed}
      aria-selected={isTab ? pressed : undefined}
      className={joinClasses(
        'inline-flex h-7 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-[12px] whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-45',
        FOCUS,
        outlined && 'border',
        pressed
          ? joinClasses(
              'bg-accent-soft font-bold text-accent-ink',
              outlined && 'border-accent',
            )
          : joinClasses(
              'font-semibold text-muted enabled:hover:bg-sunken enabled:hover:text-ink',
              outlined && 'border-line',
            ),
        className,
      )}
      type={type}
    >
      {children}
    </button>
  );
});

/** Compact inline button classes used by the realtime toolbars (exact look). */
export const REALTIME_BUTTON_CLASS = {
  primary:
    'inline-flex items-center justify-center gap-1.5 rounded-md bg-accent px-3.5 py-1.5 text-xs font-semibold text-white focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none disabled:opacity-40',
  danger:
    'inline-flex items-center justify-center gap-1.5 rounded-md bg-danger px-3.5 py-1.5 text-xs font-semibold text-white focus-visible:ring-2 focus-visible:ring-danger/40 focus-visible:outline-none disabled:opacity-40',
  secondary:
    'inline-flex items-center justify-center gap-1.5 rounded-md border border-line bg-sunken px-3 py-1.5 text-xs font-medium text-ink hover:border-accent focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none disabled:opacity-40',
} as const;

export type RealtimeButtonVariant = keyof typeof REALTIME_BUTTON_CLASS;

export const ACTION_BUTTON_PRESET_CLASS = {
  sidebarFilter:
    'flex h-9 w-full items-center gap-2 border-b border-line px-2 text-left text-[13px] text-muted transition-colors hover:text-ink',
  heroCta:
    'inline-flex h-[46px] items-center gap-2.5 rounded-[10px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-7 text-[15px] font-extrabold text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-all hover:brightness-110',
  tabIcon: 'inline-grid h-[18px] w-[18px] place-items-center rounded-[5px]',
} as const;

export type ActionButtonPreset = keyof typeof ACTION_BUTTON_PRESET_CLASS;

/**
 * Shared button for exact-layout inline controls (realtime toolbar actions,
 * window chrome, compact text links, and single-surface triggers).
 */
export const ActionButton = forwardRef<
  HTMLButtonElement,
  ButtonHTMLAttributes<HTMLButtonElement> & {
    tone?: RealtimeButtonVariant;
    preset?: ActionButtonPreset;
  }
>(function ActionButton(
  { className, preset, tone, type = 'button', ...rest },
  ref,
) {
  const base = tone
    ? REALTIME_BUTTON_CLASS[tone]
    : preset
      ? ACTION_BUTTON_PRESET_CLASS[preset]
      : undefined;
  return (
    <button
      {...rest}
      ref={ref}
      type={type}
      className={joinClasses(base, className) || undefined}
    />
  );
});

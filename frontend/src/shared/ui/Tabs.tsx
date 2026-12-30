import { forwardRef, type ReactNode, type HTMLAttributes, type ButtonHTMLAttributes } from 'react';

import { FOCUS_RING } from './focusRing';

export type TabListVariant = 'underline' | 'realtime' | 'chips' | 'segmented';

const TAB_LIST_CLASSES: Record<TabListVariant, string> = {
  underline: 'flex items-center gap-1 overflow-x-auto',
  realtime:
    'flex items-center gap-1 overflow-x-auto border-b border-line px-[26px] whitespace-nowrap',
  chips: 'flex items-center gap-1',
  segmented: 'flex rounded-lg bg-sunken p-0.5',
};

interface TabListProps extends HTMLAttributes<HTMLDivElement> {
  variant?: TabListVariant;
  children: ReactNode;
}

/** Shared accessible tablist wrapper preserving each surface's exact classes. */
export function TabList({
  variant = 'underline',
  className = '',
  children,
  ...props
}: TabListProps) {
  const base = TAB_LIST_CLASSES[variant];

  return (
    <div
      role="tablist"
      className={className ? `${base} ${className}` : base}
      {...props}
    >
      {children}
    </div>
  );
}

interface TabProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  selected: boolean;
  variant?: 'underline' | 'realtime';
  children: ReactNode;
}

/** Shared tab button preserving exact underline and realtime tab styles. */
export const Tab = forwardRef<HTMLButtonElement, TabProps>(function Tab(
  { selected, variant = 'underline', className = '', type = 'button', children, ...props },
  ref,
) {
  const variantClass =
    variant === 'realtime'
      ? `inline-flex shrink-0 items-center gap-1.5 px-3 py-2.5 text-[12.5px] transition-colors focus-visible:outline-none ${
          selected
            ? 'font-bold text-ink shadow-[inset_0_-2px_0_var(--cl-accent)]'
            : 'font-semibold text-muted hover:text-ink'
        }`
      : `px-2.5 py-2 text-[12.5px] whitespace-nowrap transition-colors ${FOCUS_RING} ${
          selected
            ? 'font-bold text-ink shadow-[inset_0_-2px_0_var(--cl-accent)]'
            : 'font-semibold text-muted hover:text-ink'
        }`;

  return (
    <button
      {...props}
      ref={ref}
      type={type}
      role="tab"
      aria-selected={selected}
      tabIndex={selected ? 0 : -1}
      className={className ? `${variantClass} ${className}` : variantClass}
    >
      {children}
    </button>
  );
});

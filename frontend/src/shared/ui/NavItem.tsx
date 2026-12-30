import { forwardRef, type ButtonHTMLAttributes } from 'react';

export type NavItemVariant = 'raw' | 'sidebar';

export interface NavItemProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  active?: boolean;
  variant?: NavItemVariant;
}

/** Shared navigation item button keeping exact sidebar and section nav styling. */
export const NavItem = forwardRef<HTMLButtonElement, NavItemProps>(
  function NavItem(
    { active = false, className = '', type = 'button', variant = 'raw', ...rest },
    ref,
  ) {
    const base =
      variant === 'sidebar'
        ? `group flex w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-left text-[13.5px] whitespace-nowrap transition-colors ${
            active
              ? 'bg-sunken font-bold text-ink'
              : 'font-semibold text-muted hover:bg-sunken hover:text-ink'
          }`
        : '';

    const merged = base ? (className ? `${base} ${className}` : base) : className;

    return <button {...rest} ref={ref} type={type} className={merged || undefined} />;
  },
);

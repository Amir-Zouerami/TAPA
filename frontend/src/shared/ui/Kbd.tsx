import type { ReactNode } from 'react';

export type KbdVariant = 'default' | 'inverse' | 'inverseCompact';

const KBD_VARIANT_CLASSES: Record<KbdVariant, string> = {
  default: 'cl-kbd',
  inverse:
    'rounded-[5px] bg-white/20 px-1.5 py-0.5 font-mono text-[10.5px] font-semibold text-white',
  inverseCompact:
    'rounded-[5px] bg-white/20 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-white',
};

interface KbdProps {
  children: ReactNode;
  variant?: KbdVariant;
  className?: string;
}

/** Keyboard shortcut keycap matching the theme token or inverse accent bar. */
export function Kbd({ children, variant = 'default', className = '' }: KbdProps) {
  const base = KBD_VARIANT_CLASSES[variant];

  return <kbd className={className ? `${base} ${className}` : base}>{children}</kbd>;
}

import type { ReactNode } from 'react';

export type BadgeVariant = 'deprecated' | 'pill' | 'statusPill' | 'tag' | 'warnTag';

const BADGE_VARIANT_CLASSES: Record<BadgeVariant, string> = {
  deprecated:
    'rounded-md bg-warn-soft px-2 py-0.5 text-[11px] font-semibold text-warn-ink',
  pill: 'rounded-full px-2 py-0.5 text-[11px] font-semibold',
  statusPill: 'rounded-full px-2.5 py-1 text-[11.5px] font-bold',
  tag: 'rounded bg-canvas px-1.5 py-0.5 text-[10px]',
  warnTag: 'rounded bg-warn-soft px-1 py-0.5 text-[9px] font-medium text-warn-ink',
};

interface BadgeProps {
  variant?: BadgeVariant;
  className?: string;
  title?: string;
  children: ReactNode;
}

/** Shared status tag and pill badge preserving exact current styles. */
export function Badge({
  variant = 'tag',
  className = '',
  title,
  children,
}: BadgeProps) {
  const base = BADGE_VARIANT_CLASSES[variant];

  return (
    <span title={title} className={className ? `${base} ${className}` : base}>
      {children}
    </span>
  );
}

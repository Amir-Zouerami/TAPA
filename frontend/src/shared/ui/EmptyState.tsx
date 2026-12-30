import type { ReactNode } from 'react';

export type EmptyStateVariant =
  | 'inline'
  | 'inlineMuted'
  | 'prose'
  | 'caption'
  | 'centered'
  | 'centeredSm'
  | 'centeredRow'
  | 'centeredStack';

const EMPTY_STATE_CLASSES: Record<EmptyStateVariant, string> = {
  inline: 'text-subtle',
  inlineMuted: 'text-muted',
  prose: 'text-[12.5px] text-muted',
  caption: 'py-2 text-[11px] text-subtle',
  centered: 'p-8 text-center text-subtle',
  centeredSm: 'p-6 text-center text-subtle',
  centeredRow: 'flex items-center justify-center gap-2 py-8 text-subtle',
  centeredStack:
    'flex flex-col items-center gap-2 p-8 text-center text-xs text-subtle',
};

interface EmptyStateProps {
  variant?: EmptyStateVariant;
  className?: string;
  children: ReactNode;
}

/** Shared empty-state wrapper keeping each surface's exact spacing and text. */
export function EmptyState({
  variant = 'centered',
  className = '',
  children,
}: EmptyStateProps) {
  const base = EMPTY_STATE_CLASSES[variant];
  const cls = className ? `${className} ${base}` : base;

  if (variant === 'prose') {
    return <p className={cls}>{children}</p>;
  }

  return <div className={cls}>{children}</div>;
}

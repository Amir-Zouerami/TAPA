import type { ReactNode } from 'react';

interface ToolbarProps {
  children: ReactNode;
  className?: string;
  ariaLabel?: string;
}

/** Shared horizontal action toolbar row keeping exact caller spacing. */
export function Toolbar({
  children,
  className = 'flex items-center gap-2',
  ariaLabel,
}: ToolbarProps) {
  return (
    <div role="toolbar" aria-label={ariaLabel} className={className}>
      {children}
    </div>
  );
}

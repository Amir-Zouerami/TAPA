import type { ReactNode } from 'react';

/**
 * Action buttons laid over the right end of a tree row while it is hovered or
 * focused, so the row's name keeps the whole width the rest of the time. The
 * row must be `group relative`.
 */
export function RowActions({ children }: { children: ReactNode }) {
  return (
    <div className="absolute top-1/2 right-1 flex -translate-y-1/2 items-center gap-0.5 rounded-md bg-sunken pl-1 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 has-[[aria-expanded=true]]:opacity-100 [@media(hover:none)]:opacity-100">
      {children}
    </div>
  );
}

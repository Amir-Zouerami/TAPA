import { forwardRef, type ButtonHTMLAttributes } from 'react';

export interface TreeRowProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  selected?: boolean;
}

/** Shared interactive tree-row button for collections, folders, and environments. */
export const TreeRow = forwardRef<HTMLButtonElement, TreeRowProps>(
  function TreeRow({ type = 'button', ...rest }, ref) {
    return <button {...rest} ref={ref} type={type} />;
  },
);

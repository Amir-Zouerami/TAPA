import type { ReactNode } from 'react';

import { FOCUS_RING } from './styles';

interface FilePickerButtonProps {
  accept: string;
  children: ReactNode;
  className: string;
  disabled?: boolean;
  onFile: (file: File) => void;
}

/**
 * File input that stays in the tab order.
 *
 * The native input is visually hidden (not `display:none`) so keyboard users
 * can focus it and press Space/Enter; the wrapping label shows the focus ring.
 */
export function FilePickerButton({
  accept,
  children,
  className,
  disabled = false,
  onFile,
}: FilePickerButtonProps) {
  return (
    <label
      className={`cursor-pointer focus-within:outline-2 focus-within:outline-offset-1 focus-within:outline-accent ${disabled ? 'cursor-not-allowed opacity-50' : ''} ${className}`}
    >
      {children}

      <input
        type="file"
        accept={accept}
        disabled={disabled}
        className={`sr-only ${FOCUS_RING}`}
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = '';

          if (file) onFile(file);
        }}
      />
    </label>
  );
}

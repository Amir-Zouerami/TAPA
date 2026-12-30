import { forwardRef, type InputHTMLAttributes } from 'react';

export type CheckboxVariant = 'default' | 'sized' | 'native';

const CHECKBOX_VARIANT_CLASSES: Record<CheckboxVariant, string> = {
  default: 'accent-accent',
  sized: 'h-4 w-4 accent-accent',
  native: '',
};

interface CheckboxProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
  variant?: CheckboxVariant;
}

/** Shared checkbox primitive keeping exact sizing and accent variants. */
export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(
  function Checkbox({ variant = 'default', className = '', ...props }, ref) {
    const base = CHECKBOX_VARIANT_CLASSES[variant];
    const merged = [base, className].filter(Boolean).join(' ');

    return (
      <input
        ref={ref}
        type="checkbox"
        className={merged || undefined}
        {...props}
      />
    );
  },
);

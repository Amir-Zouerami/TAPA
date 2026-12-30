import { forwardRef, type InputHTMLAttributes } from 'react';

import { FIELD_CLASS } from './fieldStyles';

export type InputVariant = 'field' | 'workbench' | 'compact' | 'control' | 'bare';

const INPUT_VARIANT_CLASSES: Record<InputVariant, string> = {
  field: FIELD_CLASS,
  workbench:
    'rounded-lg border border-transparent bg-sunken px-3 py-1.5 font-mono text-ink outline-none transition-colors focus:border-accent/60 focus:bg-[color-mix(in_srgb,var(--cl-accent)_7%,transparent)] focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent',
  compact:
    'rounded border border-line bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink outline-none focus:border-accent focus-visible:ring-2 focus-visible:ring-accent/40',
  control:
    'rounded-md border border-line bg-surface px-2 py-1.5 text-xs text-ink outline-none focus:border-accent',
  bare: '',
};

/** Returns the exact class string for an input variant, for wrapper controls. */
export function inputClassName(
  variant: InputVariant = 'field',
  mono = false,
): string {
  const base = INPUT_VARIANT_CLASSES[variant];
  const monoClass =
    mono && variant !== 'workbench' && variant !== 'compact' ? 'font-mono' : '';

  return [base, monoClass].filter(Boolean).join(' ');
}

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  variant?: InputVariant;
  mono?: boolean;
}

/** Shared input primitive preserving each surface's exact variant styling. */
export const Input = forwardRef<HTMLInputElement, InputProps>(function Input(
  { variant = 'field', mono = false, className = '', type = 'text', ...props },
  ref,
) {
  const merged = [inputClassName(variant, mono), className]
    .filter(Boolean)
    .join(' ');

  return <input ref={ref} type={type} className={merged || undefined} {...props} />;
});

import { forwardRef, type TextareaHTMLAttributes } from 'react';

export type TextareaVariant = 'integration' | 'compact' | 'workbench' | 'env';

const TEXTAREA_VARIANT_CLASSES: Record<TextareaVariant, string> = {
  integration:
    'w-full rounded-md border border-line bg-canvas p-2 font-mono text-xs text-ink focus:border-accent focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent',
  compact:
    'rounded border border-line bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink outline-none focus:border-accent focus-visible:ring-2 focus-visible:ring-accent/40',
  workbench:
    'rounded-lg border border-transparent bg-sunken px-3 py-1.5 font-mono text-ink outline-none transition-colors focus:border-accent/60 focus:bg-[color-mix(in_srgb,var(--cl-accent)_7%,transparent)] focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent',
  env: 'w-full rounded border border-line bg-surface p-2 font-mono text-xs text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none',
};

interface TextareaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  variant?: TextareaVariant;
}

/** Shared textarea primitive preserving each surface's exact variant styling. */
export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(
  function Textarea({ variant = 'integration', className = '', ...props }, ref) {
    const base = TEXTAREA_VARIANT_CLASSES[variant];
    const merged = [base, className].filter(Boolean).join(' ');

    return <textarea ref={ref} className={merged} {...props} />;
  },
);

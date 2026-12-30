import type { ReactNode, LabelHTMLAttributes } from 'react';

export type FieldLabelVariant =
  | 'heading'
  | 'inline'
  | 'inlineTightXs'
  | 'inlineXs'
  | 'raw'
  | 'settings'
  | 'stack'
  | 'stackTight';

export const FIELD_LABEL_CLASS = 'text-[12.5px] font-semibold text-muted';
export const FIELD_HEADING_CLASS =
  'mb-1.5 text-[10.5px] font-bold tracking-[0.08em] text-muted uppercase';

const FIELD_LABEL_CLASSES: Record<FieldLabelVariant, string> = {
  heading: FIELD_HEADING_CLASS,
  inline: 'flex items-center gap-1.5 text-muted',
  inlineTightXs: 'flex items-center gap-1 text-xs text-muted',
  inlineXs: 'flex items-center gap-1.5 text-xs text-muted',
  raw: '',
  settings: FIELD_LABEL_CLASS,
  stack: 'flex flex-col gap-1.5',
  stackTight: 'flex flex-col gap-1',
};

interface FieldLabelProps extends LabelHTMLAttributes<HTMLLabelElement> {
  variant?: FieldLabelVariant;
  children: ReactNode;
}

/** Shared field label keeping exact settings and workbench heading styles. */
export function FieldLabel({
  variant = 'settings',
  className = '',
  children,
  ...props
}: FieldLabelProps) {
  const base = FIELD_LABEL_CLASSES[variant];

  return (
    <label className={className ? `${base} ${className}` : base} {...props}>
      {children}
    </label>
  );
}

/** Compact helper text rendered beneath a field. */
export function FieldHint({
  className = '',
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  return (
    <p className={className ? `text-xs text-subtle ${className}` : 'text-xs text-subtle'}>
      {children}
    </p>
  );
}

/** Inline validation error message for form fields. */
export function FieldError({
  className = '',
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  return (
    <p
      role="alert"
      className={
        className
          ? `text-[11.5px] text-danger-ink ${className}`
          : 'text-[11.5px] text-danger-ink'
      }
    >
      {children}
    </p>
  );
}

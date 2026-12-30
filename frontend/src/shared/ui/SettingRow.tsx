import type { ReactNode } from 'react';

import { FIELD_LABEL_CLASS } from './Field';

interface SettingRowProps {
  label: string;
  hint?: ReactNode;
  children: ReactNode;
  className?: string;
}

/** Shared stacked label + control row for Settings and Variables forms. */
export function SettingRow({
  label,
  hint,
  children,
  className = '',
}: SettingRowProps) {
  return (
    <label className={className ? `flex flex-col gap-1.5 ${className}` : 'flex flex-col gap-1.5'}>
      <span className={FIELD_LABEL_CLASS}>{label}</span>
      {children}
      {hint && <span className="text-xs text-subtle">{hint}</span>}
    </label>
  );
}

import { FieldLabel } from '@/shared/ui/Field';
import { inputClassName } from '@/shared/ui/Input';
import { NumberInput } from '@/shared/ui/NumberInput';

import { type NumericRange } from './settingsLogic';

interface NumberFieldProps {
  label: string;
  value: number;
  range: NumericRange;
  onCommit: (value: number) => void;
}

/** Labelled settings field backed by the shared integer input. */
export function NumberField({
  label,
  value,
  range,
  onCommit,
}: NumberFieldProps) {
  return (
    <FieldLabel variant="stack">
      <span className="text-[12.5px] font-semibold text-muted">{label}</span>
      <NumberInput
        label={label}
        value={value}
        min={range.min}
        max={range.max}
        onCommit={onCommit}
        className={inputClassName('field', true)}
      />
    </FieldLabel>
  );
}

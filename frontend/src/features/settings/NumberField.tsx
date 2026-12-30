import { NumberInput } from '@/shared/ui/NumberInput';

import { MONO_INPUT_CLASS } from './fieldStyles';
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
    <label className="flex flex-col gap-1.5">
      <span className="text-[12.5px] font-semibold text-muted">{label}</span>
      <NumberInput
        label={label}
        value={value}
        min={range.min}
        max={range.max}
        onCommit={onCommit}
        className={MONO_INPUT_CLASS}
      />
    </label>
  );
}

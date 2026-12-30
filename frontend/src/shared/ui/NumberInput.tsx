import { useState } from 'react';

import { commitIntDraft } from '@/shared/lib/numbers';

import { Input } from './Input';

interface NumberInputProps {
  value: number;
  min: number;
  max: number;
  onCommit: (value: number) => void;
  /** Accessible name for the input. */
  label: string;
  disabled?: boolean;
  className?: string;
}

/**
 * Integer input that keeps what the user is typing as text. In-range values are committed as they
 * are typed (so a keyboard shortcut right after typing never sees a stale value); the final clamp
 * to [min, max] happens on blur or Enter, so a half-typed "5" on the way to "5000" is never
 * rewritten under the cursor.
 */
export function NumberInput({
  value,
  min,
  max,
  onCommit,
  label,
  disabled,
  className,
}: NumberInputProps) {
  const [draft, setDraft] = useState<string | null>(null);

  const settle = () => {
    if (draft === null) return;

    onCommit(commitIntDraft(draft, min, max, value));
    setDraft(null);
  };

  return (
    <Input
      variant="bare"
      type="number"
      inputMode="numeric"
      min={min}
      max={max}
      value={draft ?? String(value)}
      aria-label={label}
      disabled={disabled}
      onChange={(e) => {
        const text = e.target.value;
        setDraft(text);

        const parsed = Number.parseInt(text, 10);
        if (!Number.isNaN(parsed) && parsed >= min && parsed <= max) {
          onCommit(parsed);
        }
      }}
      onBlur={settle}
      onKeyDown={(e) => {
        if (e.key === 'Enter') settle();
      }}
      className={className}
    />
  );
}

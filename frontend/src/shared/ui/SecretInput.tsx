import { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';

import { isKeychainValue } from '@/shared/lib/secrets';

interface SecretInputProps {
  value: string;
  onChange: (next: string) => void;
  /** Accessible name; also used for the reveal button ("Show <ariaLabel>"). */
  ariaLabel: string;
  placeholder?: string;
  /** Classes for the wrapper that holds the input and the reveal button. */
  className?: string;
  /** Classes for the input element itself (feature-specific field styling). */
  inputClassName?: string;
}

const DEFAULT_INPUT_CLASS =
  'rounded border border-line bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink outline-none focus:border-accent';

/** Credential field that stays masked until the user explicitly reveals it. */
export function SecretInput({
  value,
  onChange,
  ariaLabel,
  placeholder,
  className = '',
  inputClassName = DEFAULT_INPUT_CLASS,
}: SecretInputProps) {
  const [revealed, setRevealed] = useState(false);

  // The value lives in the OS keychain and the field only holds a stand-in: typing into it would
  // append to the stand-in and overwrite the real credential, so offer Replace instead.
  if (isKeychainValue(value)) {
    return (
      <div className={`flex items-center gap-2 ${className}`}>
        <span
          role="status"
          aria-label={`${ariaLabel}: stored in the OS keychain`}
          className={`min-w-0 flex-1 text-subtle italic ${inputClassName}`}
        >
          Stored in keychain
        </span>

        <button
          type="button"
          onClick={() => {
            onChange('');
          }}
          aria-label={`Replace stored ${ariaLabel}`}
          className="rounded border border-line px-2 py-1 text-[11px] text-muted hover:bg-sunken hover:text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
        >
          Replace
        </button>
      </div>
    );
  }

  return (
    <div className={`flex items-center gap-1 ${className}`}>
      <input
        type={revealed ? 'text' : 'password'}
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
        }}
        placeholder={placeholder}
        aria-label={ariaLabel}
        autoComplete="off"
        className={`min-w-0 flex-1 ${inputClassName}`}
      />

      <button
        type="button"
        onClick={() => {
          setRevealed((prev) => !prev);
        }}
        aria-label={revealed ? `Hide ${ariaLabel}` : `Show ${ariaLabel}`}
        aria-pressed={revealed}
        className="rounded p-1 text-subtle hover:bg-sunken hover:text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
      >
        {revealed ? (
          <EyeOff className="h-3.5 w-3.5" />
        ) : (
          <Eye className="h-3.5 w-3.5" />
        )}
      </button>
    </div>
  );
}

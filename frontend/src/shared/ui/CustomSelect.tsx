import { ChevronDown } from 'lucide-react';
import { useRef, useState, useEffect } from 'react';

export interface SelectOption<T extends string> {
  value: T;
  label: string;
  color?: string;
  mono?: boolean;
  hint?: string;
}

interface CustomSelectProps<T extends string> {
  value: T;
  options: readonly SelectOption<T>[];
  onChange: (value: T) => void;
  ariaLabel: string;
  align?: 'left' | 'right';
  className?: string;
  menuMinWidth?: string;
  disabled?: boolean;
}

/**
 * Keyboard-driven custom dropdown replacing native `<select>` controls to match
 * Campfire Lantern 2.0 popovers, coloured method verbs, and highlight states.
 */
export function CustomSelect<T extends string>({
  value,
  options,
  onChange,
  ariaLabel,
  align = 'left',
  className = '',
  menuMinWidth = '160px',
  disabled = false,
}: CustomSelectProps<T>) {
  const [open, setOpen] = useState(false);
  const [highlight, setHighlight] = useState(0);
  const wrapRef = useRef<HTMLDivElement>(null);

  const selectedIndex = Math.max(
    0,
    options.findIndex((o) => o.value === value),
  );
  const current = options[selectedIndex] ?? options[0];

  useEffect(() => {
    if (!open) return;

    const onMouseDown = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
      } else if (e.key === 'Tab') {
        setOpen(false);
      } else if (options.length === 0) {
        return;
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        e.stopPropagation();
        setHighlight((i) => (i + 1) % options.length);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        e.stopPropagation();
        setHighlight((i) => (i - 1 + options.length) % options.length);
      } else if (e.key === 'Enter') {
        e.preventDefault();
        e.stopPropagation();
        const picked = options[highlight];
        if (picked) {
          onChange(picked.value);
          setOpen(false);
        }
      }
    };

    window.addEventListener('mousedown', onMouseDown);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('mousedown', onMouseDown);
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [open, options, highlight, onChange]);

  return (
    <div ref={wrapRef} className={`relative inline-block ${className}`}>
      <button
        type="button"
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        onClick={() => {
          if (disabled || options.length === 0) return;
          setHighlight(selectedIndex);
          setOpen((o) => !o);
        }}
        onKeyDown={(e) => {
          if (!open && e.key === 'ArrowDown') {
            e.preventDefault();
            setHighlight(selectedIndex);
            setOpen(true);
          }
        }}
        className="inline-flex h-[38px] w-full items-center justify-between gap-2 rounded-lg bg-sunken px-3 text-[13px] font-semibold text-ink transition-colors hover:bg-[color-mix(in_srgb,var(--cl-sunken)_82%,var(--cl-ink)_10%)] disabled:opacity-50"
      >
        <span
          className={`truncate ${current?.mono ? 'font-mono font-extrabold tracking-wide' : ''}`}
          style={current?.color ? { color: current.color } : undefined}
        >
          {current?.label ?? value}
        </span>
        <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted" />
      </button>

      {open && (
        <div
          role="listbox"
          style={{ minWidth: menuMinWidth }}
          className={`cl-menu absolute top-[calc(100%+6px)] z-50 max-h-72 overflow-y-auto ${
            align === 'right' ? 'right-0' : 'left-0'
          }`}
        >
          {options.map((opt, idx) => {
            const active = opt.value === value;
            return (
              <button
                key={opt.value}
                type="button"
                role="option"
                aria-selected={active}
                data-highlighted={idx === highlight}
                onMouseEnter={() => {
                  setHighlight(idx);
                }}
                onClick={() => {
                  onChange(opt.value);
                  setOpen(false);
                }}
                className="cl-menu-item"
              >
                <span
                  className={
                    opt.mono ? 'font-mono text-[12px] font-extrabold' : ''
                  }
                  style={opt.color ? { color: opt.color } : undefined}
                >
                  {opt.label}
                </span>
                {opt.hint && (
                  <span className="ml-auto pl-3 text-[11px] font-medium text-muted">
                    {opt.hint}
                  </span>
                )}
                {active && (
                  <span
                    className={`${opt.hint ? 'ml-2' : 'ml-auto'} font-bold text-accent`}
                  >
                    ✓
                  </span>
                )}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}

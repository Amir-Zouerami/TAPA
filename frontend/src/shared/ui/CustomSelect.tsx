import { createPortal } from 'react-dom';
import { Search, ChevronDown } from 'lucide-react';
import { useRef, useMemo, useState, useEffect, useLayoutEffect } from 'react';

import { Input } from './Input';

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

/** Lists longer than this get a filter box, so a hundred collections stay usable. */
const SEARCH_THRESHOLD = 7;

interface MenuBox {
  left: number;
  width: number;
  maxHeight: number;
  top?: number;
  bottom?: number;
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
  const [query, setQuery] = useState('');
  const [box, setBox] = useState<MenuBox | null>(null);
  const [host, setHost] = useState<HTMLElement | null>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLDivElement>(null);

  const searchable = options.length > SEARCH_THRESHOLD;
  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();

    return q === ''
      ? options
      : options.filter((o) => o.label.toLowerCase().includes(q));
  }, [options, query]);

  const selectedIndex = Math.max(
    0,
    options.findIndex((o) => o.value === value),
  );
  const current = options[selectedIndex] ?? options[0];

  const openMenu = () => {
    setQuery('');
    setHighlight(selectedIndex);
    setOpen(true);
  };

  const close = () => {
    setOpen(false);
    setQuery('');
  };

  // Place the menu against the trigger in window coordinates, above or below
  // whichever has room, so no dialog or scroll area can clip or squeeze it.
  useLayoutEffect(() => {
    if (!open) return;

    // A modal <dialog> sits in the browser's top layer, above everything outside it,
    // so the menu must live inside the dialog to be seen; otherwise the page body.
    setHost(wrapRef.current?.closest('dialog') ?? document.body);

    const place = () => {
      const rect = buttonRef.current?.getBoundingClientRect();
      if (!rect) return;

      const minWidth = Number.parseInt(menuMinWidth, 10) || 160;
      const width = Math.min(
        window.innerWidth - 16,
        Math.max(rect.width, minWidth),
      );
      const left =
        align === 'right'
          ? Math.max(8, rect.right - width)
          : Math.min(Math.max(8, rect.left), window.innerWidth - width - 8);
      const below = window.innerHeight - rect.bottom - 14;
      const above = rect.top - 14;
      const useBelow = below >= 240 || below >= above;
      const room = useBelow ? below : above;

      setBox({
        left,
        width,
        maxHeight: Math.max(150, Math.min(420, room)),
        ...(useBelow
          ? { top: rect.bottom + 6 }
          : { bottom: window.innerHeight - rect.top + 6 }),
      });
    };

    place();
    window.addEventListener('resize', place);
    return () => {
      window.removeEventListener('resize', place);
    };
  }, [open, align, menuMinWidth]);

  // Keep the highlighted row in view while arrowing through a long list.
  useEffect(() => {
    if (!open) return;
    listRef.current
      ?.querySelector<HTMLElement>('[data-highlighted="true"]')
      ?.scrollIntoView({ block: 'nearest' });
  }, [open, highlight, shown]);

  useEffect(() => {
    if (!open) return;

    const onMouseDown = (e: MouseEvent) => {
      const target = e.target as Node;
      if (
        wrapRef.current?.contains(target) ||
        menuRef.current?.contains(target)
      ) {
        return;
      }
      close();
    };
    const onScroll = (e: Event) => {
      if (!menuRef.current?.contains(e.target as Node)) close();
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        close();
        buttonRef.current?.focus();
      } else if (e.key === 'Tab') {
        close();
      } else if (shown.length === 0) {
        return;
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        e.stopPropagation();
        setHighlight((i) => (i + 1) % shown.length);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        e.stopPropagation();
        setHighlight((i) => (i - 1 + shown.length) % shown.length);
      } else if (e.key === 'Enter') {
        e.preventDefault();
        e.stopPropagation();
        const picked = shown[highlight];
        if (picked) {
          onChange(picked.value);
          close();
          buttonRef.current?.focus();
        }
      }
    };

    window.addEventListener('mousedown', onMouseDown);
    window.addEventListener('scroll', onScroll, { capture: true });
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('mousedown', onMouseDown);
      window.removeEventListener('scroll', onScroll, { capture: true });
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [open, shown, highlight, onChange]);

  return (
    <div ref={wrapRef} className={`relative inline-block ${className}`}>
      <button
        ref={buttonRef}
        type="button"
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        onClick={() => {
          if (disabled || options.length === 0) return;
          if (open) close();
          else openMenu();
        }}
        onKeyDown={(e) => {
          if (!open && e.key === 'ArrowDown') {
            e.preventDefault();
            openMenu();
          }
        }}
        className="inline-flex h-[38px] w-full items-center justify-between gap-2 rounded-lg bg-sunken px-3 text-[13px] font-semibold text-ink transition-colors hover:bg-[color-mix(in_srgb,var(--cl-sunken)_82%,var(--cl-ink)_10%)] disabled:opacity-50"
      >
        <span
          className={`min-w-0 truncate ${current?.mono ? 'font-mono font-extrabold tracking-wide' : ''}`}
          style={current?.color ? { color: current.color } : undefined}
        >
          {current?.label ?? value}
        </span>
        <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted" />
      </button>

      {open &&
        box &&
        host &&
        createPortal(
          <div
            ref={menuRef}
            style={{
              position: 'fixed',
              left: box.left,
              width: box.width,
              top: box.top,
              bottom: box.bottom,
              maxHeight: box.maxHeight,
              zIndex: 80,
            }}
            className="cl-menu flex flex-col overflow-hidden"
          >
            {searchable && (
              <div className="mb-1.5 flex shrink-0 items-center gap-2 rounded-lg bg-sunken px-2.5">
                <Search className="h-3.5 w-3.5 shrink-0 text-muted" />
                <Input
                  variant="bare"
                  autoFocus
                  type="text"
                  value={query}
                  aria-label={`Filter ${ariaLabel}`}
                  placeholder="Type to filter…"
                  onChange={(e) => {
                    setQuery(e.target.value);
                    setHighlight(0);
                  }}
                  className="h-8 w-full bg-transparent text-[13px] text-ink outline-none placeholder:text-subtle"
                />
              </div>
            )}

            <div
              ref={listRef}
              role="listbox"
              aria-label={ariaLabel}
              className="min-h-0 flex-1 overflow-y-auto"
            >
              {shown.length === 0 && (
                <div className="px-3 py-3 text-[12.5px] text-muted">
                  Nothing matches “{query.trim()}”.
                </div>
              )}
              {shown.map((opt, idx) => {
                const active = opt.value === value;

                return (
                  <button
                    key={opt.value}
                    type="button"
                    role="option"
                    aria-selected={active}
                    data-highlighted={idx === highlight}
                    title={opt.label}
                    onMouseEnter={() => {
                      setHighlight(idx);
                    }}
                    onClick={() => {
                      onChange(opt.value);
                      close();
                      buttonRef.current?.focus();
                    }}
                    className="cl-menu-item"
                  >
                    <span
                      className={`min-w-0 truncate ${
                        opt.mono ? 'font-mono text-[12px] font-extrabold' : ''
                      }`}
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
          </div>,
          host,
        )}
    </div>
  );
}

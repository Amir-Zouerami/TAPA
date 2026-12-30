import { createPortal } from 'react-dom';
import { MoreHorizontal } from 'lucide-react';
import { useRef, useState, useEffect, type ReactNode } from 'react';

export interface RowMenuItem {
  label: string;
  icon?: ReactNode;
  onSelect: () => void;
  danger?: boolean;
  disabled?: boolean;
  /** Draws a divider above this item. */
  separated?: boolean;
}

interface RowMenuProps {
  /** Names the menu for screen readers, e.g. "Collection actions". */
  label: string;
  items: readonly RowMenuItem[];
  /** Keeps the trigger visible even when the row is not hovered. */
  alwaysVisible?: boolean;
}

const MENU_WIDTH = 224;

/**
 * A ⋯ button that opens a menu of row actions, so a tree row keeps its whole
 * width for the name. The menu is drawn on the page body, so the sidebar's
 * scroll area never clips it.
 */
export function RowMenu({ label, items, alwaysVisible = false }: RowMenuProps) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState({ top: 0, left: 0 });
  const [active, setActive] = useState(0);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  const enabled = items
    .map((item, i) => ({ item, i }))
    .filter(({ item }) => !item.disabled);

  const show = () => {
    const rect = buttonRef.current?.getBoundingClientRect();
    if (!rect) return;

    const height = items.length * 32 + 12;
    const left = Math.max(8, Math.min(rect.right - MENU_WIDTH, window.innerWidth - MENU_WIDTH - 8));
    const below = rect.bottom + 4;
    const top =
      below + height > window.innerHeight
        ? Math.max(8, rect.top - height - 4)
        : below;

    setPos({ top, left });
    setActive(enabled[0]?.i ?? 0);
    setOpen(true);
  };

  useEffect(() => {
    if (!open) return;

    const close = () => {
      setOpen(false);
    };
    const onMouseDown = (e: MouseEvent) => {
      const target = e.target as Node;
      if (menuRef.current?.contains(target) || buttonRef.current?.contains(target)) return;
      close();
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        close();
        buttonRef.current?.focus();
      } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault();
        const order = enabled.map((x) => x.i);
        const at = order.indexOf(active);
        const next = (at + (e.key === 'ArrowDown' ? 1 : -1) + order.length) % order.length;
        setActive(order[next] ?? 0);
      } else if (e.key === 'Enter') {
        e.preventDefault();
        const item = items[active];
        if (item && !item.disabled) {
          close();
          item.onSelect();
        }
      }
    };

    window.addEventListener('mousedown', onMouseDown);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    window.addEventListener('resize', close);
    window.addEventListener('blur', close);
    return () => {
      window.removeEventListener('mousedown', onMouseDown);
      window.removeEventListener('keydown', onKeyDown, { capture: true });
      window.removeEventListener('resize', close);
      window.removeEventListener('blur', close);
    };
  });

  return (
    <>
      <button
        ref={buttonRef}
        type="button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={(e) => {
          e.stopPropagation();
          if (open) setOpen(false);
          else show();
        }}
        className={`inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-subtle transition-opacity hover:bg-sunken hover:text-ink focus-visible:opacity-100 focus-visible:outline-2 focus-visible:outline-accent ${
          alwaysVisible || open
            ? 'opacity-100'
            : 'opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100'
        }`}
      >
        <MoreHorizontal className="h-3.5 w-3.5" />
      </button>

      {open &&
        createPortal(
          <div
            ref={menuRef}
            role="menu"
            aria-label={label}
            style={{ top: pos.top, left: pos.left, width: MENU_WIDTH }}
            className="fixed z-[60] rounded-xl border border-line-strong bg-surface p-1.5 shadow-modal"
          >
            {items.map((item, i) => (
              <div key={item.label}>
                {item.separated && <div className="my-1 h-px bg-line" />}
                <button
                  type="button"
                  role="menuitem"
                  disabled={item.disabled}
                  onMouseEnter={() => {
                    if (!item.disabled) setActive(i);
                  }}
                  onClick={() => {
                    setOpen(false);
                    item.onSelect();
                  }}
                  className={`flex h-8 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-[13px] font-medium disabled:cursor-not-allowed disabled:opacity-40 ${
                    item.danger ? 'text-danger-ink' : 'text-ink'
                  } ${
                    active === i
                      ? item.danger
                        ? 'bg-danger-soft'
                        : 'bg-sunken'
                      : ''
                  }`}
                >
                  <span className="flex h-4 w-4 shrink-0 items-center justify-center text-muted">
                    {item.icon}
                  </span>
                  <span className="truncate">{item.label}</span>
                </button>
              </div>
            ))}
          </div>,
          document.body,
        )}
    </>
  );
}

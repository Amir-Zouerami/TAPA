import { createPortal } from 'react-dom';
import {
  useRef,
  useState,
  useEffect,
  type ReactNode,
  useLayoutEffect,
} from 'react';

export interface ContextMenuItem {
  label: string;
  icon?: ReactNode;
  onSelect: () => void;
  disabled?: boolean;
  danger?: boolean;
  /** Draws a divider above this item. */
  separated?: boolean;
}

interface ContextMenuProps {
  x: number;
  y: number;
  items: readonly ContextMenuItem[];
  onClose: () => void;
}

const MENU_WIDTH = 248;

/**
 * A right-click menu drawn at the pointer. It stays inside the window, closes on
 * Escape, outside click, scroll or resize, and is driven with the arrow keys.
 */
export function ContextMenu({ x, y, items, onClose }: ContextMenuProps) {
  const ref = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ left: x, top: y });
  const [active, setActive] = useState(() =>
    Math.max(
      0,
      items.findIndex((i) => !i.disabled),
    ),
  );

  useLayoutEffect(() => {
    const box = ref.current?.getBoundingClientRect();
    const height = box?.height ?? items.length * 32 + 12;
    setPos({
      left: Math.max(8, Math.min(x, window.innerWidth - MENU_WIDTH - 8)),
      top: Math.max(8, Math.min(y, window.innerHeight - height - 8)),
    });
  }, [x, y, items.length]);

  useEffect(() => {
    const enabled = items.map((_, i) => i).filter((i) => !items[i]?.disabled);

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        onClose();
      } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault();
        const at = enabled.indexOf(active);
        const step = e.key === 'ArrowDown' ? 1 : -1;
        setActive(enabled[(at + step + enabled.length) % enabled.length] ?? 0);
      } else if (e.key === 'Enter') {
        e.preventDefault();
        const item = items[active];
        if (item && !item.disabled) {
          onClose();
          item.onSelect();
        }
      }
    };
    const onMouseDown = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) onClose();
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    window.addEventListener('mousedown', onMouseDown, { capture: true });
    window.addEventListener('scroll', onClose, { capture: true });
    window.addEventListener('resize', onClose);
    window.addEventListener('blur', onClose);
    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
      window.removeEventListener('mousedown', onMouseDown, { capture: true });
      window.removeEventListener('scroll', onClose, { capture: true });
      window.removeEventListener('resize', onClose);
      window.removeEventListener('blur', onClose);
    };
  }, [items, active, onClose]);

  return createPortal(
    <div
      ref={ref}
      role="menu"
      style={{ left: pos.left, top: pos.top, width: MENU_WIDTH }}
      onContextMenu={(e) => {
        e.preventDefault();
      }}
      className="fixed z-[70] rounded-xl border border-line-strong bg-surface p-1.5 shadow-modal"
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
              onClose();
              item.onSelect();
            }}
            className={`flex h-8 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-[13px] font-medium disabled:cursor-not-allowed disabled:opacity-40 ${
              item.danger ? 'text-danger-ink' : 'text-ink'
            } ${active === i ? (item.danger ? 'bg-danger-soft' : 'bg-sunken') : ''}`}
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
  );
}

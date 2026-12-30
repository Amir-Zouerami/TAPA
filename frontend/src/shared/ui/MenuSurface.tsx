import { createPortal } from 'react-dom';
import type {
  RefObject,
  ReactNode,
  MouseEventHandler,
  ButtonHTMLAttributes,
} from 'react';

export interface MenuSurfaceItem {
  label: string;
  icon?: ReactNode;
  onSelect: () => void;
  danger?: boolean;
  disabled?: boolean;
  /** Draws a divider above this item. */
  separated?: boolean;
}

interface MenuSurfaceProps {
  items: readonly MenuSurfaceItem[];
  left: number;
  top: number;
  width: number;
  zIndexClass: string;
  active: number;
  onActiveChange: (index: number) => void;
  onSelectItem: (item: MenuSurfaceItem) => void;
  menuRef?: RefObject<HTMLDivElement | null>;
  label?: string;
  onContextMenu?: MouseEventHandler<HTMLDivElement>;
}

/** Shared class string for command palette rows using cmdk's Command.Item. */
export const PALETTE_ITEM_CLASS =
  'flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] font-medium text-ink aria-selected:bg-sunken';

/** Shared class string for command palette rows without bold weight. */
export const PALETTE_REQUEST_ITEM_CLASS =
  'flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2 text-[13px] text-ink aria-selected:bg-sunken';

interface MenuItemRowProps {
  item: MenuSurfaceItem;
  active: boolean;
  onMouseEnter: () => void;
  onClick: () => void;
}

/** Reusable menu row button shared by RowMenu and ContextMenu. */
export function MenuItem({
  item,
  active,
  onMouseEnter,
  onClick,
}: MenuItemRowProps) {
  return (
    <button
      type="button"
      role="menuitem"
      disabled={item.disabled}
      onMouseEnter={onMouseEnter}
      onClick={onClick}
      className={`flex h-8 w-full items-center gap-2.5 rounded-lg px-2.5 text-left text-[13px] font-medium disabled:cursor-not-allowed disabled:opacity-40 ${
        item.danger ? 'text-danger-ink' : 'text-ink'
      } ${active ? (item.danger ? 'bg-danger-soft' : 'bg-sunken') : ''}`}
    >
      <span className="flex h-4 w-4 shrink-0 items-center justify-center text-muted">
        {item.icon}
      </span>
      <span className="truncate">{item.label}</span>
    </button>
  );
}

/** Shared class-driven menu item button for CSS `.cl-menu-item` dropdowns. */
export function MenuAction({
  className = 'cl-menu-item',
  type = 'button',
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement>) {
  return <button {...rest} type={type} className={className} />;
}

/**
 * Shared floating portal menu surface rendered on `document.body` so scroll
 * areas never clip it. Width and z-index are passed explicitly by callers.
 */
export function MenuSurface({
  items,
  left,
  top,
  width,
  zIndexClass,
  active,
  onActiveChange,
  onSelectItem,
  menuRef,
  label,
  onContextMenu,
}: MenuSurfaceProps) {
  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label={label}
      style={{ top, left, width }}
      onContextMenu={onContextMenu}
      className={`fixed ${zIndexClass} rounded-xl border border-line-strong bg-surface p-1.5 shadow-modal`}
    >
      {items.map((item, i) => (
        <div key={item.label}>
          {item.separated && <div className="my-1 h-px bg-line" />}
          <MenuItem
            item={item}
            active={active === i}
            onMouseEnter={() => {
              if (!item.disabled) onActiveChange(i);
            }}
            onClick={() => {
              onSelectItem(item);
            }}
          />
        </div>
      ))}
    </div>,
    document.body,
  );
}

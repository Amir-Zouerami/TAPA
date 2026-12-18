import { type KeyboardEvent } from 'react';

import { focusRing } from './styles';

interface TabDef<T extends string> {
  id: T;
  label: string;
}

interface TabsProps<T extends string> {
  tabs: readonly TabDef<T>[];
  value: T;
  onChange: (next: T) => void;
  label: string;
  idPrefix: string;
  className?: string;
}

/** DOM id of the tab button, used by panels for `aria-labelledby`. */
export function tabId(prefix: string, id: string): string {
  return `${prefix}-tab-${id}`;
}

/** DOM id of the shared tab panel. */
export function panelId(prefix: string): string {
  return `${prefix}-panel`;
}

/**
 * Accessible tab strip with roving tabindex and arrow/Home/End navigation.
 * The consumer renders one `role="tabpanel"` element using `panelId`.
 */
export function Tabs<T extends string>({
  tabs,
  value,
  onChange,
  label,
  idPrefix,
  className = '',
}: TabsProps<T>) {
  const handleKey = (e: KeyboardEvent<HTMLDivElement>) => {
    const index = tabs.findIndex((t) => t.id === value);
    let next = index;

    if (e.key === 'ArrowRight') next = (index + 1) % tabs.length;
    else if (e.key === 'ArrowLeft')
      next = (index - 1 + tabs.length) % tabs.length;
    else if (e.key === 'Home') next = 0;
    else if (e.key === 'End') next = tabs.length - 1;
    else return;

    e.preventDefault();

    const target = tabs[next];

    if (!target) return;

    onChange(target.id);
    document.getElementById(tabId(idPrefix, target.id))?.focus();
  };

  return (
    <div
      role="tablist"
      aria-label={label}
      onKeyDown={handleKey}
      className={`flex items-center gap-1 overflow-x-auto ${className}`}
    >
      {tabs.map((t) => {
        const selected = t.id === value;

        return (
          <button
            key={t.id}
            id={tabId(idPrefix, t.id)}
            type="button"
            role="tab"
            aria-selected={selected}
            aria-controls={panelId(idPrefix)}
            tabIndex={selected ? 0 : -1}
            onClick={() => {
              onChange(t.id);
            }}
            className={`px-2.5 py-2 text-[12.5px] whitespace-nowrap transition-colors ${focusRing} ${
              selected
                ? 'font-bold text-ink shadow-[inset_0_-2px_0_var(--cl-accent)]'
                : 'font-semibold text-muted hover:text-ink'
            }`}
          >
            {t.label}
          </button>
        );
      })}
    </div>
  );
}

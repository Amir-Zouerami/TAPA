import { type KeyboardEvent } from 'react';

import { Tab, TabList } from '@/shared/ui/Tabs';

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
    <TabList
      variant="underline"
      aria-label={label}
      onKeyDown={handleKey}
      className={className}
    >
      {tabs.map((t) => {
        const selected = t.id === value;

        return (
          <Tab
            key={t.id}
            id={tabId(idPrefix, t.id)}
            selected={selected}
            aria-controls={panelId(idPrefix)}
            onClick={() => {
              onChange(t.id);
            }}
          >
            {t.label}
          </Tab>
        );
      })}
    </TabList>
  );
}

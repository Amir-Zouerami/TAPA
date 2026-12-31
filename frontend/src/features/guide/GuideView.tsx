import { useState } from 'react';
import { Search } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { NavItem } from '@/shared/ui/NavItem';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { SCRIPT_GUIDE_SECTIONS } from './guideSectionsScripts';
import {
  type GuideSection,
  buildCoreGuideSections,
} from './guideSectionsCore';

/**
 * Offline split-page documentation matching the Campfire Lantern 2.0 Settings &
 * Guide layout: left section navigation with search, scrollable right pane with
 * the scrollbar at the far right and centred 760px prose column.
 */
export function GuideView() {
  const [activeId, setActiveId] = useState('getting-started');
  const [query, setQuery] = useState('');
  const bindings = useWorkspaceStore((s) => s.snapshot?.settings.keybindings);

  const { intro, reference } = buildCoreGuideSections(bindings);
  const sections: readonly GuideSection[] = [
    ...intro,
    ...SCRIPT_GUIDE_SECTIONS,
    ...reference,
  ];

  const q = query.trim().toLowerCase();
  const filtered = q
    ? sections.filter((s) =>
        `${s.title} ${s.summary} ${s.keywords}`.toLowerCase().includes(q),
      )
    : sections;

  const active =
    filtered.find((s) => s.id === activeId) ?? filtered[0] ?? sections[0];

  return (
    <div className="flex h-full min-h-0 bg-surface">
      <aside className="flex w-[240px] shrink-0 flex-col border-r border-line bg-side px-3 py-4">
        <div className="px-2 text-[10.5px] font-bold tracking-[0.09em] text-muted uppercase">
          Guide
        </div>
        <div className="mt-3 flex h-9 items-center gap-2 rounded-lg bg-sunken px-2.5">
          <Search className="h-3.5 w-3.5 shrink-0 text-muted" />
          <Input
            variant="bare"
            type="text"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
            }}
            placeholder="Search docs..."
            className="w-full bg-transparent text-[13px] text-ink outline-none placeholder:text-subtle"
          />
        </div>
        <nav className="mt-3 flex flex-1 flex-col gap-0.5 overflow-y-auto">
          {filtered.map((section) => {
            const on = active?.id === section.id;
            return (
              <NavItem
                key={section.id}
                onClick={() => {
                  setActiveId(section.id);
                }}
                className={`w-full rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors ${
                  on
                    ? 'bg-sunken font-bold text-ink'
                    : 'font-medium text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                {section.title}
              </NavItem>
            );
          })}
          {filtered.length === 0 && (
            <div className="px-2.5 py-4 text-[12.5px] text-muted">
              No matching guide section.
            </div>
          )}
        </nav>
      </aside>

      <div className="min-w-0 flex-1 overflow-y-auto px-8 py-8">
        {active && (
          <article className="mx-auto w-full max-w-[760px]">
            <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
              Documentation
            </span>
            <h1 className="mt-1 text-[28px] font-extrabold tracking-[-0.025em] text-ink">
              {active.title}
            </h1>
            <p className="mt-1 text-[14px] text-muted">{active.summary}</p>
            <div className="my-5 h-px bg-line" />
            {active.content}
          </article>
        )}
      </div>
    </div>
  );
}

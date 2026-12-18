import { X, Pin, Plus } from 'lucide-react';

import { MethodBadge } from '@/shared/ui/MethodBadge';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { focusRing } from './styles';

/**
 * Underline-style open request tabs matching Campfire Lantern 2.0: active tab
 * uses an inset accent bottom line, dirty dot uses accent, close icon is a
 * vertically centred SVG, and no shortcut badges clutter the tabs.
 */
export function RequestTabStrip() {
  const tabs = useWorkspaceStore((s) => s.tabs);
  const activeTabId = useWorkspaceStore((s) => s.activeTabId);
  const selectTab = useWorkspaceStore((s) => s.selectTab);
  const requestCloseTab = useWorkspaceStore((s) => s.requestCloseTab);
  const togglePinTab = useWorkspaceStore((s) => s.togglePinTab);
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);

  return (
    <div className="flex items-end gap-0.5 overflow-x-auto border-b border-line bg-surface px-[26px] pt-2">
      {tabs.map((tab) => {
        const isActive = tab.id === activeTabId;

        return (
          <div
            key={tab.id}
            className={`group relative flex max-w-[230px] shrink-0 items-center gap-2 px-3.5 py-2 text-[13px] transition-colors ${
              isActive
                ? 'font-bold text-ink shadow-[inset_0_-2px_0_var(--cl-accent)]'
                : 'font-semibold text-muted hover:text-ink'
            }`}
          >
            <button
              type="button"
              aria-current={isActive ? 'page' : undefined}
              onClick={() => {
                selectTab(tab.id);
              }}
              className={`flex min-w-0 flex-1 items-center gap-2 text-left whitespace-nowrap ${focusRing}`}
            >
              <MethodBadge method={tab.request.method} compact />
              <span className="truncate">{tab.request.name}</span>
              {tab.dirty && (
                <span
                  className="h-[7px] w-[7px] shrink-0 rounded-full bg-accent"
                  title="Unsaved changes"
                  role="img"
                  aria-label="Unsaved changes"
                />
              )}
            </button>

            <button
              type="button"
              onClick={() => {
                togglePinTab(tab.id);
              }}
              aria-pressed={tab.pinned}
              aria-label={tab.pinned ? 'Unpin tab' : 'Pin tab'}
              className={`inline-grid h-[18px] w-[18px] place-items-center rounded-[5px] ${focusRing} ${
                tab.pinned
                  ? 'text-accent'
                  : 'text-muted opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 hover:bg-sunken hover:text-ink focus-visible:opacity-100'
              }`}
              title={tab.pinned ? 'Unpin Tab' : 'Pin Tab'}
            >
              <Pin className="h-3 w-3" />
            </button>

            {!tab.pinned && (
              <button
                type="button"
                onClick={() => {
                  requestCloseTab(tab.id);
                }}
                aria-label={`Close tab ${tab.request.name}`}
                className={`inline-grid h-[18px] w-[18px] place-items-center rounded-[5px] text-muted transition-opacity hover:bg-sunken hover:text-ink ${focusRing} ${
                  isActive
                    ? 'opacity-100'
                    : 'opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 focus-visible:opacity-100'
                }`}
                title="Close Tab (Ctrl+W)"
              >
                <X className="h-3 w-3" />
              </button>
            )}
          </div>
        );
      })}

      <button
        type="button"
        onClick={() => {
          createBlankTab();
        }}
        aria-label="New request tab"
        className={`mb-1 ml-1 inline-grid h-7 w-7 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink ${focusRing}`}
        title="New Request (Ctrl+N)"
      >
        <Plus className="h-4 w-4" />
      </button>
    </div>
  );
}

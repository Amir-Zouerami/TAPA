import type { RefObject } from 'react';
import { Search, ChevronDown } from 'lucide-react';

import { TapaLogo } from '@/shared/ui/TapaLogo';
import type { WorkspaceProfile } from '@/shared/types/domain';
import type { SidebarSection } from '@/shared/stores/useWorkspaceStore';
import { CollectionsView } from '@/features/collections/CollectionsView';

import { NAV_ITEMS } from './appConfig';
import { SIDEBAR_MAX, SIDEBAR_MIN, useSidebarWidth } from './useSidebarWidth';

interface AppSidebarProps {
  narrow: boolean;
  activeWorkspace: { id: string; name: string; color: string };
  wsProfiles: WorkspaceProfile[];
  wsMenuOpen: boolean;
  wsMenuRef: RefObject<HTMLDivElement | null>;
  sidebarSection: SidebarSection;
  onCloseDrawer: () => void;
  onToggleWsMenu: () => void;
  onSwitchWorkspace: (ws: WorkspaceProfile) => void;
  onOpenCommandPalette: () => void;
  onSelectSection: (section: SidebarSection) => void;
  kbd: (commandId: string) => string;
}

/**
 * Collapsible Campfire Lantern 2.0 sidebar containing the brand mark, workspace
 * switcher, quick filter trigger, scrolling collection tree, and pinned nav.
 */
export function AppSidebar({
  narrow,
  activeWorkspace,
  wsProfiles,
  wsMenuOpen,
  wsMenuRef,
  sidebarSection,
  onCloseDrawer,
  onToggleWsMenu,
  onSwitchWorkspace,
  onOpenCommandPalette,
  onSelectSection,
  kbd,
}: AppSidebarProps) {
  const { width, setWidth, reset } = useSidebarWidth();

  const startDrag = (e: React.PointerEvent<HTMLDivElement>) => {
    e.preventDefault();
    const startX = e.clientX;
    const startWidth = width;
    const move = (ev: PointerEvent) => {
      setWidth(startWidth + ev.clientX - startX);
    };
    const stop = () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', stop);
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
    };
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', stop);
  };

  return (
    <>
      {narrow && (
        <button
          type="button"
          aria-label="Close sidebar"
          onClick={onCloseDrawer}
          className="fixed inset-0 z-30 bg-black/50"
        />
      )}
      <aside
        data-focus-zone="sidebar"
        tabIndex={-1}
        className={
          narrow
            ? 'fixed top-[38px] bottom-[28px] left-0 z-40 flex w-[268px] max-w-[85vw] flex-col gap-3 border-r border-line bg-side px-3.5 pt-[18px] pb-3 shadow-popover'
            : 'relative flex shrink-0 flex-col gap-3 border-r border-line bg-side px-3.5 pt-[18px] pb-3'
        }
        style={narrow ? undefined : { width }}
      >
        <div className="flex items-center gap-2.5 px-1.5 py-0.5">
          <TapaLogo className="h-[34px] w-[34px] shrink-0 drop-shadow-[0_4px_14px_rgba(251,120,60,0.35)]" />
          <div className="min-w-0">
            <b className="block text-[15px] leading-tight font-extrabold tracking-tight text-ink">
              TAPA
            </b>
            <span className="block truncate text-[12px] text-muted">
              Your APIs. Your machine.
            </span>
          </div>
        </div>

        <div ref={wsMenuRef} data-tour="workspace" className="relative">
          <button
            type="button"
            aria-haspopup="menu"
            aria-expanded={wsMenuOpen}
            onClick={onToggleWsMenu}
            className="flex w-full items-center gap-2.5 rounded-lg px-2 py-1.5 text-left transition-colors hover:bg-sunken"
          >
            <div
              style={
                activeWorkspace.color
                  ? { background: activeWorkspace.color, color: '#fff' }
                  : undefined
              }
              className="grid h-[30px] w-[30px] shrink-0 place-items-center rounded-[9px] bg-accent text-[13px] font-extrabold text-on-accent"
            >
              {activeWorkspace.name.slice(0, 1).toUpperCase()}
            </div>
            <div className="min-w-0 flex-1">
              <small className="block text-[11px] leading-tight text-muted">
                Workspace
              </small>
              <b className="block truncate text-[13.5px] font-bold text-ink">
                {activeWorkspace.name}
              </b>
            </div>
            <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted" />
          </button>

          {wsMenuOpen && (
            <div
              role="menu"
              className="cl-menu absolute top-[calc(100%+6px)] left-0 z-50 w-full min-w-[240px]"
            >
              <div className="px-2.5 pt-1.5 pb-1 text-[10.5px] font-bold tracking-[0.08em] text-muted uppercase">
                Workspaces
              </div>
              {wsProfiles.map((ws) => {
                const selected = ws.id === activeWorkspace.id;
                return (
                  <button
                    key={ws.id}
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      onSwitchWorkspace(ws);
                    }}
                    className="cl-menu-item"
                  >
                    <span
                      className="h-2.5 w-2.5 shrink-0 rounded-full"
                      style={{ background: ws.color || 'var(--cl-accent)' }}
                    />
                    <span className="truncate">{ws.name}</span>
                    {selected && (
                      <span className="ml-auto font-bold text-accent">✓</span>
                    )}
                  </button>
                );
              })}
              <div className="cl-menu-sep" />
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  onToggleWsMenu();
                  window.dispatchEvent(
                    new CustomEvent('tapa:workspace-dialog', {
                      detail: { mode: 'create' },
                    }),
                  );
                }}
                className="cl-menu-item"
              >
                <span>New workspace…</span>
              </button>
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  onToggleWsMenu();
                  window.dispatchEvent(
                    new CustomEvent('tapa:workspace-dialog', {
                      detail: { mode: 'edit' },
                    }),
                  );
                }}
                className="cl-menu-item"
              >
                <span>Workspace settings…</span>
              </button>
            </div>
          )}
        </div>

        <button
          type="button"
          onClick={onOpenCommandPalette}
          className="flex h-9 w-full items-center gap-2 border-b border-line px-2 text-left text-[13px] text-muted transition-colors hover:text-ink"
        >
          <Search className="h-3.5 w-3.5 shrink-0" />
          <span>Filter requests</span>
          <kbd className="cl-kbd ml-auto">{kbd('command_palette')}</kbd>
        </button>

        <div className="min-h-0 flex-1 overflow-y-auto">
          <CollectionsView />
        </div>

        <nav
          aria-label="Workspace Navigation"
          data-tour="nav"
          className="flex flex-col gap-0.5 border-t border-line pt-2"
        >
          {NAV_ITEMS.map((item) => {
            const active = sidebarSection === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  onSelectSection(item.id);
                }}
                className={`group flex w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-left text-[13.5px] whitespace-nowrap transition-colors ${
                  active
                    ? 'bg-sunken font-bold text-ink'
                    : 'font-semibold text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                <span
                  className="h-2 w-2 shrink-0 rounded-full"
                  style={{ background: item.dotColor }}
                />
                <span>{item.label}</span>
                <kbd
                  className={`cl-kbd ml-auto transition-opacity ${
                    active ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'
                  }`}
                >
                  {kbd(item.commandId)}
                </kbd>
              </button>
            );
          })}
        </nav>

        {!narrow && (
          <div
            role="separator"
            aria-orientation="vertical"
            aria-label="Resize sidebar"
            aria-valuemin={SIDEBAR_MIN}
            aria-valuemax={SIDEBAR_MAX}
            aria-valuenow={width}
            tabIndex={0}
            onPointerDown={startDrag}
            onDoubleClick={reset}
            onKeyDown={(e) => {
              if (e.key === 'ArrowLeft') {
                e.preventDefault();
                setWidth(width - 16);
              } else if (e.key === 'ArrowRight') {
                e.preventDefault();
                setWidth(width + 16);
              }
            }}
            className="group/resize absolute inset-y-0 -right-[3px] z-20 w-[6px] cursor-col-resize focus-visible:outline-none"
          >
            <span className="absolute inset-y-0 left-[2px] w-[2px] bg-transparent transition-colors group-hover/resize:bg-accent/60 group-focus-visible/resize:bg-accent group-active/resize:bg-accent" />
          </div>
        )}
      </aside>
    </>
  );
}

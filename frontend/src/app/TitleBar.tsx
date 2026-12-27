import { Window } from '@wailsio/runtime';
import { useRef, useState, useEffect } from 'react';

import { TapaLogo } from '@/shared/ui/TapaLogo';
import { formatChord, resolveChord } from '@/shared/lib/keybindings';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { buildTitleBarMenus } from './titleBarMenus';

interface TitleBarProps {
  workspaceName: string;
  onToggleTheme: () => void;
  onOpenExportEnv: () => void;
}

function isWailsRuntime(): boolean {
  return (
    typeof window !== 'undefined' &&
    Boolean((window as { wails?: unknown }).wails)
  );
}

function runWindowAction(fn: () => Promise<void> | void): void {
  if (!isWailsRuntime()) return;

  try {
    const result = fn();
    if (result instanceof Promise) {
      void result.catch(() => undefined);
    }
  } catch {
    // Running outside a Wails native window (e.g. unit tests or browser preview).
  }
}

/**
 * Minimise, maximise and close buttons. Shared by the full title bar and the bare one shown
 * while the workspace loads or fails, so a window can always be closed.
 */
export function WindowControls() {
  return (
    <div className="cl-titlebar-nodrag flex h-full items-center">
      <button
        type="button"
        title="Minimise"
        aria-label="Minimise window"
        onClick={() => {
          runWindowAction(() => Window.Minimise());
        }}
        className="grid h-full w-[46px] place-items-center text-muted transition-colors hover:bg-sunken hover:text-ink"
      >
        <svg
          viewBox="0 0 12 12"
          className="h-3 w-3 stroke-current"
          fill="none"
          strokeWidth="1.2"
        >
          <path d="M2 6h8" />
        </svg>
      </button>
      <button
        type="button"
        title="Maximise"
        aria-label="Maximise window"
        onClick={() => {
          runWindowAction(() => Window.ToggleMaximise());
        }}
        className="grid h-full w-[46px] place-items-center text-muted transition-colors hover:bg-sunken hover:text-ink"
      >
        <svg
          viewBox="0 0 12 12"
          className="h-3 w-3 stroke-current"
          fill="none"
          strokeWidth="1.2"
        >
          <rect x="2.5" y="2.5" width="7" height="7" rx="1" />
        </svg>
      </button>
      <button
        type="button"
        title="Close"
        aria-label="Close window"
        onClick={() => {
          runWindowAction(() => Window.Close());
        }}
        className="grid h-full w-[46px] place-items-center text-muted transition-colors hover:bg-[#e81123] hover:text-white"
      >
        <svg
          viewBox="0 0 12 12"
          className="h-3 w-3 stroke-current"
          fill="none"
          strokeWidth="1.2"
        >
          <path d="M2.5 2.5l7 7M9.5 2.5l-7 7" />
        </svg>
      </button>
    </div>
  );
}

/**
 * BareTitleBar is the title bar without menus, used when there is no workspace to show.
 */
export function BareTitleBar() {
  return (
    <div
      className="cl-titlebar"
      onDoubleClick={(e) => {
        if ((e.target as HTMLElement).closest('.cl-titlebar-nodrag')) return;
        runWindowAction(() => Window.ToggleMaximise());
      }}
    >
      <div className="flex h-full items-center pl-2.5">
        <TapaLogo className="h-5 w-5 shrink-0" />
      </div>
      <div className="flex-1" />
      <WindowControls />
    </div>
  );
}

/**
 * Custom 38px frameless window title bar matching Campfire Lantern 2.0.
 * Exposes drag regions everywhere except buttons/menus, double-click maximise,
 * and keyboard-accessible application menus.
 */
export function TitleBar({
  workspaceName,
  onToggleTheme,
  onOpenExportEnv,
}: TitleBarProps) {
  const [openMenuId, setOpenMenuId] = useState<string | null>(null);
  const [highlightIndex, setHighlightIndex] = useState(0);
  const barRef = useRef<HTMLDivElement>(null);

  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);
  const saveActiveRequest = useWorkspaceStore((s) => s.saveActiveRequest);
  const executeActiveRequest = useWorkspaceStore((s) => s.executeActiveRequest);
  const formatActiveBody = useWorkspaceStore((s) => s.formatActiveBody);
  const activeTabId = useWorkspaceStore((s) => s.activeTabId);
  const requestCloseTab = useWorkspaceStore((s) => s.requestCloseTab);
  const reopenClosedTab = useWorkspaceStore((s) => s.reopenClosedTab);
  const toggleZenMode = useWorkspaceStore((s) => s.toggleZenMode);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const setRealtimeTab = useWorkspaceStore((s) => s.setRealtimeTab);
  const setCommandPaletteOpen = useWorkspaceStore(
    (s) => s.setCommandPaletteOpen,
  );
  const setShortcutsDialogOpen = useWorkspaceStore(
    (s) => s.setShortcutsDialogOpen,
  );

  const bindings = snapshot?.settings.keybindings;
  const kbd = (id: string) => formatChord(resolveChord(id, bindings));

  const menus = buildTitleBarMenus({
    activeTabId,
    createBlankTab,
    saveActiveRequest,
    executeActiveRequest,
    formatActiveBody,
    requestCloseTab,
    reopenClosedTab,
    toggleZenMode,
    setSidebarSection,
    setRealtimeTab,
    setCommandPaletteOpen,
    setShortcutsDialogOpen,
    onToggleTheme,
    onOpenExportEnv,
  });

  // Keep latest menus/highlight in a ref so the global listeners attach only while a menu is open.
  const menuStateRef = useRef({ menus, highlightIndex, openMenuId });
  useEffect(() => {
    menuStateRef.current = { menus, highlightIndex, openMenuId };
  });

  // Close menu on outside click or navigate with arrow keys.
  useEffect(() => {
    if (!openMenuId) return;

    const onPointerDown = (e: MouseEvent) => {
      if (barRef.current && !barRef.current.contains(e.target as Node)) {
        setOpenMenuId(null);
      }
    };

    const onKeyDown = (e: KeyboardEvent) => {
      const {
        menus: currentMenus,
        highlightIndex: currentIdx,
        openMenuId: activeId,
      } = menuStateRef.current;
      const groupIdx = currentMenus.findIndex((m) => m.id === activeId);
      const group = currentMenus[groupIdx];
      if (!group) return;

      const selectable = group.items.filter((i) => !i.separator);

      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpenMenuId(null);
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        e.stopPropagation();
        setHighlightIndex((i) => (i + 1) % selectable.length);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        e.stopPropagation();
        setHighlightIndex(
          (i) => (i - 1 + selectable.length) % selectable.length,
        );
      } else if (e.key === 'ArrowRight') {
        e.preventDefault();
        e.stopPropagation();
        const next = currentMenus[(groupIdx + 1) % currentMenus.length];
        if (next) {
          setOpenMenuId(next.id);
          setHighlightIndex(0);
        }
      } else if (e.key === 'ArrowLeft') {
        e.preventDefault();
        e.stopPropagation();
        const prev =
          currentMenus[
            (groupIdx - 1 + currentMenus.length) % currentMenus.length
          ];
        if (prev) {
          setOpenMenuId(prev.id);
          setHighlightIndex(0);
        }
      } else if (e.key === 'Enter') {
        e.preventDefault();
        e.stopPropagation();
        const item = selectable[currentIdx];
        if (item) {
          setOpenMenuId(null);
          item.onSelect();
        }
      }
    };

    window.addEventListener('mousedown', onPointerDown);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('mousedown', onPointerDown);
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [openMenuId]);

  // Expose Alt-key focus toggle to open the File menu from anywhere.
  useEffect(() => {
    const onAltEvent = () => {
      setOpenMenuId((prev) => (prev ? null : 'file'));
      setHighlightIndex(0);
    };
    window.addEventListener('tapa:toggle-menubar', onAltEvent);
    return () => {
      window.removeEventListener('tapa:toggle-menubar', onAltEvent);
    };
  }, []);

  return (
    <div
      ref={barRef}
      className="cl-titlebar"
      onDoubleClick={(e) => {
        if ((e.target as HTMLElement).closest('.cl-titlebar-nodrag')) return;
        runWindowAction(() => Window.ToggleMaximise());
      }}
    >
      {/* Left: Logo + Application Menus */}
      <div className="flex h-full items-center gap-1.5 pl-2.5">
        <TapaLogo className="mr-1 h-5 w-5 shrink-0" />
        <nav
          aria-label="Application Menu"
          className="cl-titlebar-nodrag hidden items-center sm:flex"
        >
          {menus.map((menu) => {
            const isOpen = openMenuId === menu.id;
            const selectable = menu.items.filter((i) => !i.separator);

            return (
              <div key={menu.id} className="relative">
                <button
                  type="button"
                  aria-haspopup="menu"
                  aria-expanded={isOpen}
                  onClick={() => {
                    setOpenMenuId(isOpen ? null : menu.id);
                    setHighlightIndex(0);
                  }}
                  onMouseEnter={() => {
                    if (openMenuId && openMenuId !== menu.id) {
                      setOpenMenuId(menu.id);
                      setHighlightIndex(0);
                    }
                  }}
                  className={`rounded-md px-2.5 py-1 text-[12.5px] font-semibold transition-colors ${
                    isOpen
                      ? 'bg-sunken text-ink'
                      : 'text-muted hover:bg-sunken hover:text-ink'
                  }`}
                >
                  {menu.label}
                </button>

                {isOpen && (
                  <div
                    role="menu"
                    className="cl-menu absolute top-[calc(100%+4px)] left-0 z-50 min-w-[230px]"
                  >
                    {menu.items.map((item) => {
                      if (item.separator) {
                        return <div key={item.label} className="cl-menu-sep" />;
                      }

                      const selectableIdx = selectable.indexOf(item);
                      const highlighted = selectableIdx === highlightIndex;
                      const shortcutText = item.commandId
                        ? kbd(item.commandId)
                        : item.shortcut;

                      return (
                        <button
                          key={item.label}
                          type="button"
                          role="menuitem"
                          data-highlighted={highlighted}
                          onMouseEnter={() => {
                            setHighlightIndex(selectableIdx);
                          }}
                          onClick={() => {
                            setOpenMenuId(null);
                            item.onSelect();
                          }}
                          className="cl-menu-item"
                        >
                          <span>{item.label}</span>
                          {shortcutText && (
                            <span className="ml-auto pl-4 font-mono text-[11px] font-medium whitespace-nowrap text-muted">
                              {shortcutText}
                            </span>
                          )}
                        </button>
                      );
                    })}
                  </div>
                )}
              </div>
            );
          })}
        </nav>
      </div>

      {/* Centre: Workspace title */}
      <div className="pointer-events-none absolute left-1/2 max-w-[45%] -translate-x-1/2 truncate text-[12px] font-semibold text-muted">
        {workspaceName} · TAPA
      </div>

      <WindowControls />
    </div>
  );
}

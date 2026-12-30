import { Application } from '@wailsio/runtime';
import { useRef, useState, useEffect, useCallback } from 'react';

import { useMediaQuery } from '@/shared/lib/useMediaQuery';
import { subscribeChangeEvents } from '@/shared/lib/changeEvents';
import { wailsTransport } from '@/shared/adapters/wailsTransport';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { formatChord, resolveChord } from '@/shared/lib/keybindings';
import type { Keybinding, Environment } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { useWorkspaceProfilesStore } from '@/shared/stores/useWorkspaceProfilesStore';

import { AppHeader } from './AppHeader';
import { useWarmUp } from './useWarmUp';
import { AppSidebar } from './AppSidebar';
import { WS_FALLBACK } from './appConfig';
import { useAppTheme } from './useAppTheme';
import { AppMainView } from './AppMainView';
import { AppOverlays } from './AppOverlays';
import { AppStatusBar } from './AppStatusBar';
import { useUpdateCheck } from './useUpdateCheck';
import { useAppKeyboard } from './useAppKeyboard';
import { TitleBar, BareTitleBar } from './TitleBar';

interface AppProps {
  transport?: WorkspaceTransport;
}

const EMPTY_KEYBINDINGS: Keybinding[] = [];
const EMPTY_ENVIRONMENTS: Environment[] = [];

/**
 * Root Campfire Lantern 2.0 application shell with frameless custom title bar,
 * collapsible sidebar, custom environment dropdown, capture-phase keyboard
 * registry, command palette, and status bar.
 */
export function App({ transport = wailsTransport }: AppProps) {
  const init = useWorkspaceStore((s) => s.init);
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const loading = useWorkspaceStore((s) => s.loading);
  const loadError = useWorkspaceStore((s) => s.loadError);
  const sidebarSection = useWorkspaceStore((s) => s.sidebarSection);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const goBackPage = useWorkspaceStore((s) => s.goBackPage);
  const zenMode = useWorkspaceStore((s) => s.zenMode);
  const toggleZenMode = useWorkspaceStore((s) => s.toggleZenMode);
  const commandPaletteOpen = useWorkspaceStore((s) => s.commandPaletteOpen);
  const setCommandPaletteOpen = useWorkspaceStore(
    (s) => s.setCommandPaletteOpen,
  );
  const setShortcutsDialogOpen = useWorkspaceStore(
    (s) => s.setShortcutsDialogOpen,
  );
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const setActiveEnvId = useWorkspaceStore((s) => s.setActiveEnvId);
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);
  const saveActiveRequest = useWorkspaceStore((s) => s.saveActiveRequest);
  const formatActiveBody = useWorkspaceStore((s) => s.formatActiveBody);
  const executeActiveRequest = useWorkspaceStore((s) => s.executeActiveRequest);
  const activeTabId = useWorkspaceStore((s) => s.activeTabId);
  const requestCloseTab = useWorkspaceStore((s) => s.requestCloseTab);
  const reopenClosedTab = useWorkspaceStore((s) => s.reopenClosedTab);
  const stepTab = useWorkspaceStore((s) => s.stepTab);
  const jumpTab = useWorkspaceStore((s) => s.jumpTab);
  const toast = useWorkspaceStore((s) => s.toast);

  const wsProfiles = useWorkspaceProfilesStore((s) => s.profiles);
  const wsActiveId = useWorkspaceProfilesStore((s) => s.activeId);
  const loadWsProfiles = useWorkspaceProfilesStore((s) => s.loadProfiles);
  const switchWs = useWorkspaceProfilesStore((s) => s.switchTo);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const activeWorkspace =
    wsProfiles.find((p) => p.id === wsActiveId) ?? wsProfiles[0] ?? WS_FALLBACK;

  const [envMenuOpen, setEnvMenuOpen] = useState(false);
  const [wsMenuOpen, setWsMenuOpen] = useState(false);
  const [envHighlight, setEnvHighlight] = useState(0);
  const envMenuRef = useRef<HTMLDivElement>(null);
  const wsMenuRef = useRef<HTMLDivElement>(null);

  const narrow = useMediaQuery('(max-width: 767px)');
  const drawerContext = `${activeTabId ?? ''}|${sidebarSection}|${String(narrow)}`;
  const [drawerStamp, setDrawerStamp] = useState<string | null>(null);
  const drawerOpen = drawerStamp === drawerContext;
  const setDrawerOpen = (open: boolean | ((prev: boolean) => boolean)) => {
    const next = typeof open === 'function' ? open(drawerOpen) : open;
    setDrawerStamp(next ? drawerContext : null);
  };

  useEffect(() => {
    void init(transport);
    void loadWsProfiles(transport).catch(() => undefined);
  }, [init, loadWsProfiles, transport]);

  useEffect(() => {
    let timer: number | undefined;

    const unsub = subscribeChangeEvents((ev) => {
      if (ev.topic === 'agents') return;

      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        const state = useWorkspaceStore.getState();
        if (state.transport) {
          void state.refreshSnapshot();
        }
        if (ev.topic === 'workspaces') {
          void loadWsProfiles(transport).catch(() => undefined);
        }
      }, 60);
    });

    return () => {
      window.clearTimeout(timer);
      unsub();
    };
  }, [loadWsProfiles, transport]);

  useUpdateCheck(transport, snapshot !== null);
  useWarmUp(snapshot !== null);

  const { effectiveTheme, toggleTheme } = useAppTheme({
    themeSetting: snapshot?.settings.theme ?? 'dark',
    accentSetting: snapshot?.settings.accent ?? 'blue',
    uiFontSize: snapshot?.settings.uiFontSize,
    workspaceColor: activeWorkspace.color,
  });

  // Close topbar/sidebar popovers on outside click or Escape.
  useEffect(() => {
    if (!envMenuOpen && !wsMenuOpen) return;

    const onMouseDown = (e: MouseEvent) => {
      if (
        envMenuOpen &&
        envMenuRef.current &&
        !envMenuRef.current.contains(e.target as Node)
      ) {
        setEnvMenuOpen(false);
      }
      if (
        wsMenuOpen &&
        wsMenuRef.current &&
        !wsMenuRef.current.contains(e.target as Node)
      ) {
        setWsMenuOpen(false);
      }
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setEnvMenuOpen(false);
        setWsMenuOpen(false);
      }
    };

    window.addEventListener('mousedown', onMouseDown);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('mousedown', onMouseDown);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [envMenuOpen, wsMenuOpen]);

  const openExportEnv = useCallback(() => {
    window.dispatchEvent(new CustomEvent('tapa:export-env', { detail: {} }));
  }, []);

  const runCommand = useCallback(
    (commandId: string) => {
      switch (commandId) {
        case 'command_palette':
        case 'command_palette_alt':
          setCommandPaletteOpen(true);
          break;
        case 'nav_collections':
          setSidebarSection('collections');
          break;
        case 'nav_realtime':
          setSidebarSection('realtime');
          break;
        case 'nav_environments':
        case 'manage_environments':
          setSidebarSection('environments');
          break;
        case 'nav_history':
          setSidebarSection('history');
          break;
        case 'nav_integrations':
          setSidebarSection('integrations');
          break;
        case 'nav_guide':
          setSidebarSection('guide');
          break;
        case 'nav_settings':
          setSidebarSection('settings');
          break;
        case 'shortcuts_help':
          setShortcutsDialogOpen(true);
          break;
        case 'new_tab':
          createBlankTab();
          break;
        case 'close_tab':
          // On Settings, Guide and the other pages Ctrl+W closes the page and
          // returns to the workbench; only there does it close a request tab.
          if (sidebarSection !== 'collections') setSidebarSection('collections');
          else if (activeTabId) requestCloseTab(activeTabId);
          break;
        case 'reopen_tab':
          reopenClosedTab();
          break;
        case 'next_tab':
          stepTab(1);
          break;
        case 'prev_tab':
          stepTab(-1);
          break;
        case 'send_request':
          void executeActiveRequest();
          break;
        case 'save_request':
          void saveActiveRequest();
          break;
        case 'focus_url':
          setSidebarSection('collections');
          document.getElementById('tapa-url-input')?.focus();
          break;
        case 'format_body':
          void formatActiveBody();
          break;
        case 'toggle_zen':
          toggleZenMode();
          break;
        case 'toggle_theme':
          toggleTheme();
          break;
        case 'export_environments':
          openExportEnv();
          break;
        case 'select_environment':
          setWsMenuOpen(false);
          setEnvMenuOpen((prev) => {
            const next = !prev;
            if (next) {
              requestAnimationFrame(() => {
                envMenuRef.current
                  ?.querySelector<HTMLButtonElement>(
                    'button[aria-haspopup="listbox"]',
                  )
                  ?.focus();
              });
            }
            return next;
          });
          break;
        case 'switch_workspace':
          setWsMenuOpen((prev) => !prev);
          break;
        case 'new_workspace':
          window.dispatchEvent(
            new CustomEvent('tapa:workspace-dialog', {
              detail: { mode: 'create' },
            }),
          );
          break;
        case 'replay_welcome':
          window.dispatchEvent(new CustomEvent('tapa:replay-welcome'));
          break;
        case 'focus_next_zone': {
          const zones = Array.from(
            document.querySelectorAll<HTMLElement>('[data-focus-zone]'),
          );
          if (zones.length === 0) break;
          const active = document.activeElement;
          const idx = zones.findIndex((z) => z.contains(active));
          const nextZone = zones[(idx + 1) % zones.length];
          nextZone?.focus();
          break;
        }
        default:
          break;
      }
    },
    [
      activeTabId,
      createBlankTab,
      executeActiveRequest,
      formatActiveBody,
      openExportEnv,
      reopenClosedTab,
      requestCloseTab,
      saveActiveRequest,
      setCommandPaletteOpen,
      setShortcutsDialogOpen,
      setSidebarSection,
      sidebarSection,
      stepTab,
      toggleTheme,
      toggleZenMode,
    ],
  );

  // Ctrl/Cmd+Q quits from any state, including a workspace that failed to load.
  useEffect(() => {
    const onQuit = (e: KeyboardEvent) => {
      if (
        (e.ctrlKey || e.metaKey) &&
        !e.shiftKey &&
        !e.altKey &&
        e.key.toLowerCase() === 'q'
      ) {
        e.preventDefault();
        void Application.Quit().catch(() => undefined);
      }
    };
    window.addEventListener('keydown', onQuit);
    return () => {
      window.removeEventListener('keydown', onQuit);
    };
  }, []);

  useAppKeyboard({
    keybindings: snapshot?.settings.keybindings ?? EMPTY_KEYBINDINGS,
    environments: snapshot?.environments ?? EMPTY_ENVIRONMENTS,
    sidebarSection,
    commandPaletteOpen,
    setCommandPaletteOpen,
    setShortcutsDialogOpen,
    goBackPage,
    jumpTab,
    setActiveEnvId,
    runCommand,
  });

  if (loading && !snapshot) {
    return (
      <div className="flex h-screen flex-col bg-canvas">
        <BareTitleBar />
        <div className="flex flex-1 items-center justify-center text-[13px] text-muted">
          Loading TAPA workspace...
        </div>
      </div>
    );
  }

  if (loadError) {
    return (
      <div className="flex h-screen flex-col bg-canvas">
        <BareTitleBar />
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-[13px] text-danger">
          <div className="font-bold">Failed to load workspace</div>
          <div className="font-mono text-[12px]">{loadError}</div>
          <div className="mt-3 text-muted">Press Ctrl+Q to quit.</div>
        </div>
      </div>
    );
  }

  if (!snapshot) return null;

  const userEnvs = snapshot.environments.filter((e) => !e.isGlobal);
  const activeEnv = userEnvs.find((e) => e.id === activeEnvId);
  const bindings = snapshot.settings.keybindings;
  const kbd = (id: string) => formatChord(resolveChord(id, bindings));

  const envOptions: Array<{ id: string; name: string }> = [
    { id: '', name: 'No Environment' },
    ...userEnvs.map((e) => ({ id: e.id, name: e.name })),
  ];

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-canvas text-ink">
      {/* Custom Frameless Title Bar (38px) */}
      <TitleBar
        workspaceName={activeWorkspace.name}
        onToggleTheme={toggleTheme}
        onOpenExportEnv={openExportEnv}
      />

      {/* Shell Body: Sidebar + (Top bar + Main Pane) */}
      <div className="flex min-h-0 flex-1 overflow-hidden">
        {/* Sidebar (268px, collapsible via Ctrl+B) */}
        {!zenMode && (!narrow || drawerOpen) && (
          <AppSidebar
            narrow={narrow}
            activeWorkspace={activeWorkspace}
            wsProfiles={wsProfiles}
            wsMenuOpen={wsMenuOpen}
            wsMenuRef={wsMenuRef}
            sidebarSection={sidebarSection}
            onCloseDrawer={() => {
              setDrawerOpen(false);
            }}
            onToggleWsMenu={() => {
              setWsMenuOpen((prev) => !prev);
            }}
            onSwitchWorkspace={(ws) => {
              setWsMenuOpen(false);
              if (ws.id === activeWorkspace.id) return;
              void switchWs(transport, ws.id)
                .then(() => {
                  showToast(`Switched to "${ws.name}"`, 'info');
                })
                .catch((err: unknown) => {
                  showToast(
                    err instanceof Error
                      ? err.message
                      : 'Failed to switch workspace',
                    'error',
                  );
                });
            }}
            onOpenCommandPalette={() => {
              setCommandPaletteOpen(true);
            }}
            onSelectSection={setSidebarSection}
            kbd={kbd}
          />
        )}

        {/* Right Column: Top Bar + Main Page */}
        <div className="flex min-w-0 flex-1 flex-col overflow-hidden bg-surface">
          <AppHeader
            narrow={narrow}
            zenMode={zenMode}
            workspaceName={activeWorkspace.name}
            sidebarSection={sidebarSection}
            activeEnvId={activeEnvId}
            activeEnvName={activeEnv?.name}
            envOptions={envOptions}
            envMenuOpen={envMenuOpen}
            envHighlight={envHighlight}
            envMenuRef={envMenuRef}
            effectiveTheme={effectiveTheme}
            onToggleSidebar={() => {
              if (zenMode) {
                toggleZenMode();
              } else {
                setDrawerOpen((o) => !o);
              }
            }}
            onOpenCommandPalette={() => {
              setCommandPaletteOpen(true);
            }}
            onToggleEnvMenu={() => {
              setEnvMenuOpen((o) => !o);
              setEnvHighlight(
                Math.max(
                  0,
                  envOptions.findIndex((opt) => opt.id === activeEnvId),
                ),
              );
            }}
            onSetEnvMenuOpen={setEnvMenuOpen}
            onSetEnvHighlight={setEnvHighlight}
            onSelectEnv={setActiveEnvId}
            onManageEnvs={() => {
              setEnvMenuOpen(false);
              setSidebarSection('environments');
            }}
            onExportEnvs={() => {
              setEnvMenuOpen(false);
              openExportEnv();
            }}
            onToggleTheme={toggleTheme}
            kbd={kbd}
          />

          <main
            data-focus-zone="main"
            tabIndex={-1}
            className="min-h-0 flex-1 overflow-hidden"
          >
            <AppMainView section={sidebarSection} />
          </main>
        </div>
      </div>

      <AppStatusBar
        workspaceName={activeWorkspace.name}
        workspaceColor={activeWorkspace.color}
        activeEnvName={activeEnv?.name}
        storageBackend={snapshot.storageBackend}
        kbd={kbd}
      />

      <AppOverlays toast={toast} onRunCommand={runCommand} />
    </div>
  );
}

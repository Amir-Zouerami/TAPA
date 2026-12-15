import type {
  RealtimeSubTab,
  SidebarSection,
} from '@/shared/stores/workspaceTypes';

export interface TitleBarMenuItem {
  label: string;
  commandId?: string;
  shortcut?: string;
  separator?: boolean;
  onSelect: () => void;
}

export interface TitleBarMenuGroup {
  id: string;
  label: string;
  items: TitleBarMenuItem[];
}

export interface TitleBarMenuDeps {
  activeTabId: string | null;
  createBlankTab: () => void;
  saveActiveRequest: () => Promise<void>;
  executeActiveRequest: () => Promise<void>;
  formatActiveBody: () => Promise<void>;
  requestCloseTab: (tabId: string) => void;
  reopenClosedTab: () => void;
  toggleZenMode: () => void;
  setSidebarSection: (section: SidebarSection) => void;
  setRealtimeTab: (tab: RealtimeSubTab) => void;
  setCommandPaletteOpen: (open: boolean) => void;
  setShortcutsDialogOpen: (open: boolean) => void;
  onToggleTheme: () => void;
  onOpenExportEnv: () => void;
}

/** Builds the application menu groups shown inside the frameless 38px TitleBar. */
export function buildTitleBarMenus(deps: TitleBarMenuDeps): TitleBarMenuGroup[] {
  return [
    {
      id: 'file',
      label: 'File',
      items: [
        {
          label: 'New Request',
          commandId: 'new_tab',
          onSelect: () => {
            deps.createBlankTab();
          },
        },
        {
          label: 'Save Request',
          commandId: 'save_request',
          onSelect: () => {
            void deps.saveActiveRequest();
          },
        },
        {
          label: 'Close Tab',
          commandId: 'close_tab',
          onSelect: () => {
            if (deps.activeTabId) deps.requestCloseTab(deps.activeTabId);
          },
        },
        {
          label: 'Reopen Closed Tab',
          commandId: 'reopen_tab',
          onSelect: deps.reopenClosedTab,
        },
        { label: 'sep-1', separator: true, onSelect: () => undefined },
        {
          label: 'Export Environments…',
          commandId: 'export_environments',
          onSelect: deps.onOpenExportEnv,
        },
        {
          label: 'Settings',
          commandId: 'nav_settings',
          onSelect: () => {
            deps.setSidebarSection('settings');
          },
        },
      ],
    },
    {
      id: 'edit',
      label: 'Edit',
      items: [
        {
          label: 'Focus Address Bar',
          commandId: 'focus_url',
          onSelect: () => {
            deps.setSidebarSection('collections');
            document.getElementById('tapa-url-input')?.focus();
          },
        },
        {
          label: 'Format Request Body',
          commandId: 'format_body',
          onSelect: () => {
            void deps.formatActiveBody();
          },
        },
        {
          label: 'Send Request',
          commandId: 'send_request',
          onSelect: () => {
            void deps.executeActiveRequest();
          },
        },
      ],
    },
    {
      id: 'view',
      label: 'View',
      items: [
        {
          label: 'Command Palette',
          commandId: 'command_palette',
          onSelect: () => {
            deps.setCommandPaletteOpen(true);
          },
        },
        {
          label: 'Toggle Sidebar / Focus Mode',
          commandId: 'toggle_zen',
          onSelect: deps.toggleZenMode,
        },
        {
          label: 'Toggle Light / Dark Theme',
          commandId: 'toggle_theme',
          onSelect: deps.onToggleTheme,
        },
        { label: 'sep-2', separator: true, onSelect: () => undefined },
        {
          label: 'Collections',
          commandId: 'nav_collections',
          onSelect: () => {
            deps.setSidebarSection('collections');
          },
        },
        {
          label: 'Streams & Mock',
          commandId: 'nav_realtime',
          onSelect: () => {
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'Environments',
          commandId: 'nav_environments',
          onSelect: () => {
            deps.setSidebarSection('environments');
          },
        },
        {
          label: 'History',
          commandId: 'nav_history',
          onSelect: () => {
            deps.setSidebarSection('history');
          },
        },
        {
          label: 'OpenAPI & Sync',
          commandId: 'nav_integrations',
          onSelect: () => {
            deps.setSidebarSection('integrations');
          },
        },
      ],
    },
    {
      id: 'tools',
      label: 'Tools',
      items: [
        {
          label: 'WebSocket Client',
          onSelect: () => {
            deps.setRealtimeTab('websocket');
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'SSE Client',
          onSelect: () => {
            deps.setRealtimeTab('sse');
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'MQTT 5.0 Client',
          onSelect: () => {
            deps.setRealtimeTab('mqtt');
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'gRPC Client',
          onSelect: () => {
            deps.setRealtimeTab('grpc');
            deps.setSidebarSection('realtime');
          },
        },
        { label: 'sep-3', separator: true, onSelect: () => undefined },
        {
          label: 'Mock Server',
          onSelect: () => {
            deps.setRealtimeTab('mock');
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'Capture Proxy',
          onSelect: () => {
            deps.setRealtimeTab('proxy');
            deps.setSidebarSection('realtime');
          },
        },
        {
          label: 'Load Tester',
          onSelect: () => {
            deps.setRealtimeTab('load');
            deps.setSidebarSection('realtime');
          },
        },
      ],
    },
    {
      id: 'help',
      label: 'Help',
      items: [
        {
          label: 'Guide',
          commandId: 'nav_guide',
          onSelect: () => {
            deps.setSidebarSection('guide');
          },
        },
        {
          label: 'Keyboard Shortcuts',
          commandId: 'shortcuts_help',
          onSelect: () => {
            deps.setShortcutsDialogOpen(true);
          },
        },
        {
          label: 'Replay Welcome Tour',
          commandId: 'replay_welcome',
          onSelect: () => {
            window.dispatchEvent(new CustomEvent('tapa:replay-welcome'));
          },
        },
      ],
    },
  ];
}

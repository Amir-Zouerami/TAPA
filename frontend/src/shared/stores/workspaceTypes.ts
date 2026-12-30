import type { SettingsPageId } from '@/shared/lib/settingsPages';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import type {
  HttpRequest,
  StreamSession,
  ExecutionResult,
  WorkspaceSnapshot,
} from '@/shared/types/domain';

export type SidebarSection =
  | 'collections'
  | 'realtime'
  | 'environments'
  | 'history'
  | 'integrations'
  | 'guide'
  | 'settings';

export type ExplorerMode = 'list' | 'map';

export type RealtimeSubTab =
  | 'websocket'
  | 'sse'
  | 'mqtt'
  | 'socketio'
  | 'grpc'
  | 'mock'
  | 'load'
  | 'proxy';

export type ToastTone = 'info' | 'success' | 'error';

/**
 * One open request tab. `isNew` marks a request that has never been persisted
 * (blank tab, deep link, history replay) so a snapshot that lacks its id is not
 * mistaken for a remote deletion. `orphaned` marks a previously saved request
 * that vanished from the workspace while the tab held unsaved edits.
 */
export interface OpenTab {
  id: string;
  request: HttpRequest;
  dirty: boolean;
  pinned: boolean;
  isNew: boolean;
  orphaned: boolean;
  result: ExecutionResult | null;
  executingId: string | null;
  error: string | null;
}

export interface ToastMessage {
  id: string;
  text: string;
  tone: ToastTone;
}

export interface WorkspaceCoreState {
  transport: WorkspaceTransport | null;
  snapshot: WorkspaceSnapshot | null;
  loading: boolean;
  loadError: string | null;
  activeEnvId: string;
  cookieJarVersion: number;

  init: (transport: WorkspaceTransport) => Promise<void>;
  refreshSnapshot: () => Promise<void>;
  /** Reloads only the history list; a send changes nothing else unless a script touched the environment. */
  refreshHistory: () => Promise<void>;
  setActiveEnvId: (envId: string) => void;
}

export interface UiState {
  sidebarSection: SidebarSection;
  /** Which Settings page is showing, so the palette and links can open one directly. */
  settingsPage: SettingsPageId;
  /** True while Settings holds edits that were not saved; leaving the page then asks first. */
  settingsDirty: boolean;
  /** The page the user tried to go to while Settings had unsaved edits, until they decide. */
  pendingLeave: SidebarSection | null;
  navHistory: SidebarSection[];
  explorerMode: ExplorerMode;
  zenMode: boolean;
  commandPaletteOpen: boolean;
  shortcutsDialogOpen: boolean;
  toast: ToastMessage | null;
  /**
   * Realtime UI state lives here for backward compatibility only; new code
   * should keep it local to the realtime feature.
   */
  realtimeSession: StreamSession | null;
  realtimeTab: RealtimeSubTab;

  setSidebarSection: (section: SidebarSection) => void;
  openSettingsPage: (page: SettingsPageId) => void;
  setSettingsPage: (page: SettingsPageId) => void;
  setSettingsDirty: (dirty: boolean) => void;
  /** Goes where the user was heading before the unsaved-settings question. */
  confirmLeave: () => void;
  cancelLeave: () => void;
  goBackPage: () => void;
  setExplorerMode: (mode: ExplorerMode) => void;
  toggleZenMode: () => void;
  setCommandPaletteOpen: (open: boolean) => void;
  setShortcutsDialogOpen: (open: boolean) => void;
  setRealtimeSession: (session: StreamSession | null) => void;
  setRealtimeTab: (tab: RealtimeSubTab) => void;
  showToast: (text: string, tone?: ToastTone) => void;
}

export interface TabsState {
  tabs: OpenTab[];
  closedTabs: OpenTab[];
  activeTabId: string | null;
  pendingCloseTabId: string | null;

  /** Opens (or focuses) a tab for req; result pre-fills its response pane. */
  openRequestTab: (req: HttpRequest, result?: ExecutionResult) => void;
  createBlankTab: (collectionId?: string, folderId?: string) => void;
  requestCloseTab: (tabId: string) => void;
  confirmCloseTab: () => void;
  cancelCloseTab: () => void;
  closeTab: (tabId: string) => void;
  reopenClosedTab: () => void;
  stepTab: (delta: number) => void;
  jumpTab: (index: number) => void;
  closeTabIfPresent: (requestId: string) => void;
  detachDeletedFolderFromTabs: (
    folderId: string,
    allDeletedIds?: string[],
  ) => void;
  selectTab: (tabId: string) => void;
  togglePinTab: (tabId: string) => void;
  updateTabRequest: (
    tabId: string,
    updater: (prev: HttpRequest) => HttpRequest,
    markDirty?: boolean,
  ) => void;
  updateActiveRequest: (
    updater: (prev: HttpRequest) => HttpRequest,
    markDirty?: boolean,
  ) => void;
}

export interface ExecutionState {
  /** The never-saved tab waiting for the user to pick a collection, or null. */
  savePromptTabId: string | null;
  /** Saves the active tab; a tab that was never saved asks where it goes first. */
  saveActiveRequest: () => Promise<void>;
  closeSavePrompt: () => void;
  /** Files the prompted tab under the chosen collection and folder, then saves it. */
  saveNewRequestTo: (
    collectionId: string,
    folderId: string,
    name: string,
  ) => Promise<void>;
  formatActiveBody: () => Promise<void>;
  executeActiveRequest: () => Promise<void>;
  cancelActiveExecution: () => Promise<void>;
}

export type WorkspaceState = WorkspaceCoreState &
  UiState &
  TabsState &
  ExecutionState;

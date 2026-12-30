import type { StateCreator } from 'zustand';

import { newId } from '@/shared/lib/ids';
import { syncUrlToQueryParams } from '@/shared/lib/urlParams';
import { defaultCollectionId } from '@/shared/lib/collections';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import type { HttpRequest, UserSettings } from '@/shared/types/domain';
import { disposeEditorModelsForRequest } from '@/shared/lib/editorModels';
import type {
  OpenTab,
  TabsState,
  WorkspaceState,
} from '@/shared/stores/workspaceTypes';

/**
 * Builds the unsaved request a "New Request" tab starts from, seeded from the
 * user's default timeout/redirect/SSL settings.
 */
export function createBlankRequest(
  collectionId: string,
  folderId = '',
  settings?: UserSettings,
): HttpRequest {
  return {
    id: newId('req'),
    collectionId,
    folderId,
    name: 'Untitled Request',
    method: 'GET',
    // Empty on purpose: a fresh tab must not point at a third-party server that a stray Send contacts.
    url: '',
    queryParams: [],
    pathParams: [],
    headers: [],
    cookies: [],
    auth: { type: 'inherit' },
    bodyFormat: 'none',
    body: '',
    graphQL: { query: '', variables: '{}' },
    formData: [],
    timeoutMs: settings?.defaultTimeoutMs ?? 30000,
    followRedirects: settings?.followRedirects ?? true,
    maxRedirects: settings?.maxRedirects ?? 10,
    stripReferer: false,
    verifySsl: settings?.verifySslDefault ?? true,
    autoEncodeUrl: true,
    position: 0,
    updatedAt: new Date().toISOString(),
  };
}

function newTab(
  request: HttpRequest,
  flags: Pick<OpenTab, 'dirty' | 'isNew'>,
): OpenTab {
  return {
    id: request.id,
    request,
    dirty: flags.dirty,
    pinned: false,
    isNew: flags.isNew,
    orphaned: false,
    result: null,
    executingId: null,
    error: null,
  };
}

/**
 * Parses `?query` text into the params table for requests that arrive with a
 * URL but no structured params (history replays, deep links).
 */
function withQueryParams(request: HttpRequest): HttpRequest {
  return request.queryParams.length === 0 && request.url.includes('?')
    ? { ...request, queryParams: syncUrlToQueryParams(request.url, []) }
    : request;
}

/**
 * Tab lifecycle: opening, closing, pinning and editing request tabs. Session
 * persistence is not done here; the store subscribes to `tabs` instead so no
 * action can forget to persist.
 */
const MAX_CLOSED_TABS = 15;

/**
 * Where a tab action sends the user: the workbench. From Settings with unsaved
 * edits it only raises the "save changes?" question and leaves the page alone.
 */
function toWorkbench(s: WorkspaceState): Partial<WorkspaceState> {
  if (s.sidebarSection === 'settings' && s.settingsDirty) {
    return { pendingLeave: 'collections', zenMode: false };
  }

  return { sidebarSection: 'collections', zenMode: false };
}

export const createTabsSlice: StateCreator<
  WorkspaceState,
  [],
  [],
  TabsState
> = (set, get) => ({
  tabs: [],
  closedTabs: [],
  activeTabId: null,
  pendingCloseTabId: null,

  openRequestTab(rawReq, result) {
    const snapshot = get().snapshot;
    const request = withQueryParams(
      normalizeHttpRequest(rawReq, snapshot?.settings),
    );
    const isSaved = snapshot?.requests.some((r) => r.id === request.id);

    set((s) => {
      const chrome = toWorkbench(s);

      if (s.tabs.some((t) => t.id === request.id)) {
        return { activeTabId: request.id, ...chrome };
      }

      return {
        tabs: [
          ...s.tabs,
          {
            ...newTab(request, { dirty: false, isNew: !isSaved }),
            result: result ?? null,
          },
        ],
        activeTabId: request.id,
        ...chrome,
      };
    });
  },

  createBlankTab(collectionId, folderId = '') {
    const snapshot = get().snapshot;
    const parentId = collectionId ?? defaultCollectionId(snapshot);

    if (!parentId) {
      get().showToast('Create a collection before adding requests', 'error');

      return;
    }

    const blank = createBlankRequest(parentId, folderId, snapshot?.settings);

    set((s) => ({
      tabs: [...s.tabs, newTab(blank, { dirty: true, isNew: true })],
      activeTabId: blank.id,
      ...toWorkbench(s),
    }));
  },

  requestCloseTab(tabId) {
    const tab = get().tabs.find((t) => t.id === tabId);

    if (!tab) return;

    if (tab.pinned) {
      get().showToast('Unpin the tab to close it', 'info');

      return;
    }

    if (tab.dirty) {
      set({ pendingCloseTabId: tabId });
    } else {
      get().closeTab(tabId);
    }
  },

  confirmCloseTab() {
    const id = get().pendingCloseTabId;

    set({ pendingCloseTabId: null });

    if (id) get().closeTab(id);
  },

  cancelCloseTab() {
    set({ pendingCloseTabId: null });
  },

  closeTab(tabId) {
    const closing = get().tabs.find((t) => t.id === tabId);

    if (!closing) return;

    if (closing.executingId) {
      void get()
        .transport?.cancelExecution(closing.executingId)
        .catch(() => undefined);
    }

    set((s) => {
      const idx = s.tabs.findIndex((t) => t.id === tabId);
      const nextTabs = s.tabs.filter((t) => t.id !== tabId);
      const neighbor = nextTabs[idx] ?? nextTabs[idx - 1];
      const nextClosed = [
        ...s.closedTabs,
        { ...closing, executingId: null },
      ].slice(-MAX_CLOSED_TABS);

      return {
        tabs: nextTabs,
        closedTabs: nextClosed,
        activeTabId:
          s.activeTabId === tabId ? (neighbor?.id ?? null) : s.activeTabId,
      };
    });

    disposeEditorModelsForRequest(tabId);
  },

  reopenClosedTab() {
    set((s) => {
      const last = s.closedTabs[s.closedTabs.length - 1];

      if (!last) return {};

      const remainingClosed = s.closedTabs.slice(0, -1);

      if (s.tabs.some((t) => t.id === last.id)) {
        return {
          closedTabs: remainingClosed,
          activeTabId: last.id,
          ...toWorkbench(s),
        };
      }

      return {
        tabs: [...s.tabs, last],
        closedTabs: remainingClosed,
        activeTabId: last.id,
        ...toWorkbench(s),
      };
    });
  },

  stepTab(delta) {
    set((s) => {
      if (s.tabs.length === 0) return {};

      const idx = s.tabs.findIndex((t) => t.id === s.activeTabId);
      const start = idx === -1 ? 0 : idx;
      const nextIdx = (start + delta + s.tabs.length) % s.tabs.length;
      const next = s.tabs[nextIdx];

      if (!next) return {};

      return {
        activeTabId: next.id,
        ...toWorkbench(s),
      };
    });
  },

  jumpTab(index) {
    set((s) => {
      const target = s.tabs[index];

      if (!target) return {};

      return {
        activeTabId: target.id,
        ...toWorkbench(s),
      };
    });
  },

  closeTabIfPresent(requestId) {
    if (get().tabs.some((t) => t.id === requestId)) get().closeTab(requestId);
  },

  detachDeletedFolderFromTabs(folderId, allDeletedIds) {
    const removed = new Set(allDeletedIds ?? [folderId]);

    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.request.folderId && removed.has(t.request.folderId)
          ? { ...t, request: { ...t.request, folderId: '' } }
          : t,
      ),
    }));
  },

  selectTab(tabId) {
    // An unknown id would blank the workbench and be persisted as the active tab.
    if (!get().tabs.some((t) => t.id === tabId)) return;

    set({ activeTabId: tabId });
  },

  togglePinTab(tabId) {
    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.id === tabId ? { ...t, pinned: !t.pinned } : t,
      ),
    }));
  },

  updateTabRequest(tabId, updater, markDirty = true) {
    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.id === tabId
          ? {
              ...t,
              request: updater(t.request),
              dirty: markDirty ? true : t.dirty,
            }
          : t,
      ),
    }));
  },

  updateActiveRequest(updater, markDirty = true) {
    const activeId = get().activeTabId;

    if (!activeId) return;

    get().updateTabRequest(activeId, updater, markDirty);
  },
});

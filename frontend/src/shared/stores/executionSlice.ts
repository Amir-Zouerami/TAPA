import type { StateCreator } from 'zustand';

import { newId } from '@/shared/lib/ids';
import { errorMessage } from '@/shared/lib/errors';
import type {
  OpenTab,
  ExecutionState,
  WorkspaceState,
} from '@/shared/stores/workspaceTypes';

function activeTab(state: WorkspaceState): OpenTab | undefined {
  return state.tabs.find((t) => t.id === state.activeTabId);
}

/**
 * Request actions on the active tab: save, format, send and cancel. Each one
 * re-checks tab state after its await so edits typed (or tabs closed) while
 * the call was in flight are never overwritten.
 */
export const createExecutionSlice: StateCreator<
  WorkspaceState,
  [],
  [],
  ExecutionState
> = (set, get) => {
  function patchTab(tabId: string, patch: (tab: OpenTab) => OpenTab): void {
    set((s) => ({ tabs: s.tabs.map((t) => (t.id === tabId ? patch(t) : t)) }));
  }

  /**
   * A send only adds a history row, so refresh just that. The whole workspace is reloaded only
   * when a script changed the environment, because reloading it can be tens of megabytes.
   */
  async function refreshAfterSend(environmentChanged: boolean): Promise<void> {
    try {
      if (environmentChanged) await get().refreshSnapshot();
      else await get().refreshHistory();
    } catch (err) {
      get().showToast(
        errorMessage(err, 'Failed to refresh workspace data'),
        'error',
      );
    }
  }

  /** Writes one tab's request to its collection, after the target was chosen. */
  async function persistTab(tabId: string): Promise<void> {
    const state = get();
    const { transport, snapshot, showToast } = state;
    const tab = state.tabs.find((t) => t.id === tabId);

    if (!transport || !tab) return;

    const parentCol = snapshot?.collections.find(
      (c) => c.id === tab.request.collectionId,
    );

    if (parentCol?.syncMode === 'readonly') {
      showToast(
        `"${parentCol.name}" is Read-Only (Schematica contract)`,
        'error',
      );

      return;
    }

    if (snapshot && !parentCol) {
      showToast('Pick an existing collection before saving', 'error');

      return;
    }

    const requestSent = tab.request;

    try {
      const saved = await transport.saveRequest(requestSent);

      patchTab(tab.id, (t) =>
        // Preserve edits typed while saveRequest was in flight.
        t.request !== requestSent
          ? { ...t, dirty: true, isNew: false, orphaned: false }
          : {
              ...t,
              request: saved,
              dirty: false,
              isNew: false,
              orphaned: false,
            },
      );

      await get().refreshSnapshot();
      showToast(`Saved "${saved.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to save request'), 'error');
    }
  }

  return {
    savePromptTabId: null,

    async saveActiveRequest() {
      const state = get();
      const tab = activeTab(state);

      if (!state.transport || !tab) return;

      // A request that was never saved has no home yet: ask where it goes.
      if (tab.isNew && state.snapshot) {
        set({ savePromptTabId: tab.id });

        return;
      }

      await persistTab(tab.id);
    },

    closeSavePrompt() {
      set({ savePromptTabId: null });
    },

    async saveNewRequestTo(collectionId, folderId, name) {
      const tabId = get().savePromptTabId;

      set({ savePromptTabId: null });
      if (!tabId) return;

      patchTab(tabId, (t) => ({
        ...t,
        request: {
          ...t.request,
          collectionId,
          folderId,
          name: name.trim() || t.request.name,
        },
      }));

      await persistTab(tabId);
    },

    async formatActiveBody() {
      const state = get();
      const tab = activeTab(state);

      if (!state.transport || !tab) return;
      if (tab.request.bodyFormat !== 'json' || !tab.request.body.trim()) return;

      const original = tab.request.body;

      try {
        const formatted = await state.transport.prettyFormatJson(original);

        // Only apply if the user has not typed since the request started.
        patchTab(tab.id, (t) =>
          t.request.body === original
            ? { ...t, request: { ...t.request, body: formatted }, dirty: true }
            : t,
        );
      } catch {
        state.showToast('Body is not valid JSON', 'error');
      }
    },

    async executeActiveRequest() {
      const state = get();
      const { transport, activeEnvId } = state;
      const tab = activeTab(state);

      if (!transport || !tab || tab.executingId) return;

      const executionId = newId('exec');
      const isCurrent = (t: OpenTab) => t.executingId === executionId;

      patchTab(tab.id, (t) => ({
        ...t,
        executingId: executionId,
        error: null,
      }));

      try {
        const result = await transport.executeRequest(
          tab.request,
          activeEnvId,
          executionId,
        );

        set((s) => ({
          cookieJarVersion: s.cookieJarVersion + 1,
          tabs: s.tabs.map((t) =>
            t.id === tab.id && isCurrent(t)
              ? { ...t, executingId: null, result, error: null }
              : t,
          ),
        }));

        await refreshAfterSend(
          Object.keys(result.scriptOutput.envUpdates ?? {}).length > 0,
        );
      } catch (err) {
        patchTab(tab.id, (t) =>
          isCurrent(t)
            ? { ...t, executingId: null, error: errorMessage(err) }
            : t,
        );

        // A failed send is recorded in the history too.
        await refreshAfterSend(false);
      }
    },

    async cancelActiveExecution() {
      const state = get();
      const tab = activeTab(state);
      const executingId = tab?.executingId;

      if (!state.transport || !tab || !executingId) return;

      try {
        const cancelled = await state.transport.cancelExecution(executingId);

        // Nothing was in flight: the request already finished and its result
        // is about to land, so leave the tab alone.
        if (!cancelled) return;

        patchTab(tab.id, (t) =>
          t.executingId === executingId
            ? { ...t, executingId: null, error: 'Request cancelled' }
            : t,
        );
      } catch (err) {
        state.showToast(errorMessage(err, 'Failed to cancel request'), 'error');
      }
    },
  };
};

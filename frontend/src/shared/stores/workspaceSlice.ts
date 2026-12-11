import type { StateCreator } from 'zustand';

import { errorMessage } from '@/shared/lib/errors';
import { confirmDestructive } from '@/shared/lib/confirm';
import { reconcileTabs } from '@/shared/stores/tabsReconcile';
import { handleLaunchAction } from '@/shared/lib/launchActions';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { disposeEditorModelsForRequest } from '@/shared/lib/editorModels';
import type { LaunchAction, WorkspaceSnapshot } from '@/shared/types/domain';
import type {
  OpenTab,
  WorkspaceState,
  WorkspaceCoreState,
} from '@/shared/stores/workspaceTypes';
import {
  loadSession,
  restoreTabs,
  readActiveEnvId,
  writeActiveEnvId,
} from '@/shared/lib/sessionPersistence';

let initializingTransport: WorkspaceTransport | null = null;
let refreshSeq = 0;
let latestRefresh: Promise<void> = Promise.resolve();

function pickActiveEnv(snap: WorkspaceSnapshot, preferred: string): string {
  const selectable = snap.environments.filter((e) => !e.isGlobal);

  return selectable.some((e) => e.id === preferred)
    ? preferred
    : (selectable[0]?.id ?? '');
}

function openTabFor(request: OpenTab['request']): OpenTab {
  return {
    id: request.id,
    request,
    dirty: false,
    pinned: false,
    isNew: false,
    orphaned: false,
    result: null,
    executingId: null,
    error: null,
  };
}

/**
 * Rebuilds the tab strip for a fresh launch: persisted tabs (including unsaved
 * drafts) first, then the first saved request as a fallback so the workbench
 * is never empty on a populated workspace.
 */
function initialTabState(snap: WorkspaceSnapshot): {
  tabs: OpenTab[];
  activeTabId: string | null;
} {
  const session = loadSession();
  let tabs = restoreTabs(session.tabs, snap);

  const first = snap.requests[0];

  if (tabs.length === 0 && first) tabs = [openTabFor(first)];

  const activeTabId = tabs.some((t) => t.id === session.activeTabId)
    ? session.activeTabId
    : (tabs[0]?.id ?? null);

  return { tabs, activeTabId };
}

/**
 * Core workspace data: transport, snapshot loading and refresh, and the
 * active environment. Tab and execution behaviour live in sibling slices.
 */
export const createWorkspaceSlice: StateCreator<
  WorkspaceState,
  [],
  [],
  WorkspaceCoreState
> = (set, get) => {
  async function runLaunchAction(
    transport: WorkspaceTransport,
    snapshot: WorkspaceSnapshot,
  ): Promise<void> {
    let launch: LaunchAction;

    try {
      launch = await transport.consumePendingLaunchAction();
    } catch (err) {
      get().showToast(
        `Could not read launch request: ${errorMessage(err)}`,
        'error',
      );

      return;
    }

    await handleLaunchAction(launch, {
      transport,
      snapshot,
      confirm: confirmDestructive,
      openRequestTab: get().openRequestTab,
      setActiveEnvId: get().setActiveEnvId,
      setSidebarSection: get().setSidebarSection,
      refreshSnapshot: get().refreshSnapshot,
      showToast: get().showToast,
    });
  }

  function warnIfSecretsUnprotected(transport: WorkspaceTransport): void {
    void transport
      .getSecretStorageStatus()
      .then((status) => {
        if (status.degraded) get().showToast(status.message, 'error');
      })
      .catch(() => undefined);
  }

  async function doRefresh(seq: number): Promise<void> {
    const transport = get().transport;
    if (!transport) return;

    const snap = await transport.getWorkspaceSnapshot();

    // A newer refresh started while this one was in flight; its result wins.
    if (seq !== refreshSeq) return;

    const currentEnvId = get().activeEnvId;
    const envStillValid =
      currentEnvId === '' ||
      snap.environments.some((e) => e.id === currentEnvId && !e.isGlobal);
    const activeEnvId = envStillValid ? currentEnvId : pickActiveEnv(snap, '');

    if (!envStillValid) writeActiveEnvId(activeEnvId);

    const removedIds: string[] = [];

    set((st) => {
      const reconciled = reconcileTabs(st.tabs, snap.requests, st.activeTabId);
      removedIds.push(...reconciled.removedIds);

      return {
        snapshot: snap,
        activeEnvId,
        tabs: reconciled.tabs,
        activeTabId: reconciled.activeTabId,
      };
    });

    for (const id of removedIds) disposeEditorModelsForRequest(id);
  }

  return {
    transport: null,
    snapshot: null,
    loading: false,
    loadError: null,
    activeEnvId: '',
    cookieJarVersion: 0,

    async init(transport) {
      if (initializingTransport === transport) return;
      if (get().transport === transport && get().snapshot !== null) return;

      initializingTransport = transport;
      set({ transport, loading: true, loadError: null });

      try {
        const snapshot = await transport.getWorkspaceSnapshot();

        set({
          snapshot,
          loading: false,
          activeEnvId: pickActiveEnv(snapshot, readActiveEnvId()),
          ...initialTabState(snapshot),
        });

        warnIfSecretsUnprotected(transport);
        await runLaunchAction(transport, snapshot);
      } catch (err) {
        set({ loading: false, loadError: errorMessage(err) });
      } finally {
        if (initializingTransport === transport) initializingTransport = null;
      }
    },

    refreshSnapshot() {
      refreshSeq += 1;

      const mine = doRefresh(refreshSeq);
      latestRefresh = mine;

      // A superseded call resolves only once the winning refresh has landed,
      // so `await refreshSnapshot()` always observes fresh state.
      return mine.then(() => latestRefresh);
    },

    async refreshHistory() {
      const transport = get().transport;
      if (!transport) return;

      const history = await transport.listHistory();

      set((st) =>
        st.snapshot ? { snapshot: { ...st.snapshot, history } } : st,
      );
    },

    setActiveEnvId(envId) {
      writeActiveEnvId(envId);
      set({ activeEnvId: envId });
    },
  };
};

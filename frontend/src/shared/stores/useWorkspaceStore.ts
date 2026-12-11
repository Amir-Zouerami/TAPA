import { create } from 'zustand';

import { createUiSlice } from '@/shared/stores/uiSlice';
import { createTabsSlice } from '@/shared/stores/tabsSlice';
import { saveSession } from '@/shared/lib/sessionPersistence';
import type { WorkspaceState } from '@/shared/stores/workspaceTypes';
import { createWorkspaceSlice } from '@/shared/stores/workspaceSlice';
import { createExecutionSlice } from '@/shared/stores/executionSlice';

export type {
  OpenTab,
  RealtimeSubTab,
  SidebarSection,
} from '@/shared/stores/workspaceTypes';

const PERSIST_DEBOUNCE_MS = 400;

/**
 * Central Zustand workbench store. It is composed from slices (workspace data,
 * tabs, execution, UI chrome) that share one state object, so existing
 * `useWorkspaceStore((s) => s.x)` selectors keep working.
 */
export const useWorkspaceStore = create<WorkspaceState>()((...args) => ({
  ...createWorkspaceSlice(...args),
  ...createTabsSlice(...args),
  ...createExecutionSlice(...args),
  ...createUiSlice(...args),
}));

let persistTimer: ReturnType<typeof setTimeout> | null = null;

function persistNow(): void {
  if (persistTimer) clearTimeout(persistTimer);

  persistTimer = null;

  const { tabs, activeTabId } = useWorkspaceStore.getState();

  saveSession(tabs, activeTabId);
}

/**
 * Writes the session synchronously, bypassing the debounce. Called when the
 * window is about to go away so the last keystrokes survive.
 */
function flushSessionPersistence(): void {
  if (persistTimer) persistNow();
}

// Flush the debounced session before the window goes away so the last keystrokes survive.
window.addEventListener('pagehide', flushSessionPersistence);

// Persist from one subscription (not from each action) so no current or future
// action can forget it, and debounce because dirty drafts are serialized.
useWorkspaceStore.subscribe((state, prev) => {
  if (state.tabs === prev.tabs && state.activeTabId === prev.activeTabId) {
    return;
  }

  if (persistTimer) clearTimeout(persistTimer);

  persistTimer = setTimeout(persistNow, PERSIST_DEBOUNCE_MS);
});

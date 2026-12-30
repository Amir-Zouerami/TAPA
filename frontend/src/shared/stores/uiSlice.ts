import type { StateCreator } from 'zustand';

import { newId } from '@/shared/lib/ids';
import type { UiState, WorkspaceState } from '@/shared/stores/workspaceTypes';

const TOAST_MS = 3200;
const ERROR_TOAST_MS = 7000;

let toastTimer: ReturnType<typeof setTimeout> | null = null;

/**
 * Window chrome state (sidebar, zen mode, palette, toast) kept apart from the
 * workspace data so chrome toggles never touch request or tab state.
 */
const MAX_NAV_HISTORY = 30;

export const createUiSlice: StateCreator<WorkspaceState, [], [], UiState> = (
  set,
  get,
) => ({
  sidebarSection: 'collections',
  settingsPage: 'appearance',
  settingsDirty: false,
  pendingLeave: null,
  navHistory: [],
  explorerMode: 'list',
  zenMode: false,
  commandPaletteOpen: false,
  shortcutsDialogOpen: false,
  toast: null,
  realtimeSession: null,
  realtimeTab: 'websocket',

  setSidebarSection(section) {
    const { sidebarSection, settingsDirty } = get();

    // Unsaved settings: hold the move and let the dialog ask what to do.
    if (
      sidebarSection === 'settings' &&
      section !== 'settings' &&
      settingsDirty
    ) {
      set({ pendingLeave: section });

      return;
    }

    set((s) => {
      if (s.sidebarSection === section) {
        return { zenMode: false };
      }

      const nextHistory = [...s.navHistory, s.sidebarSection].slice(
        -MAX_NAV_HISTORY,
      );

      return {
        sidebarSection: section,
        navHistory: nextHistory,
        zenMode: false,
      };
    });
  },

  setSettingsPage(page) {
    set({ settingsPage: page });
  },

  openSettingsPage(page) {
    set({ settingsPage: page });
    get().setSidebarSection('settings');
  },

  setSettingsDirty(dirty) {
    set({ settingsDirty: dirty });
  },

  confirmLeave() {
    const target = get().pendingLeave;

    set({ pendingLeave: null, settingsDirty: false });
    if (target) get().setSidebarSection(target);
  },

  cancelLeave() {
    set({ pendingLeave: null });
  },

  goBackPage() {
    const { sidebarSection, settingsDirty, navHistory } = get();
    const previous = navHistory[navHistory.length - 1];

    if (sidebarSection === 'settings' && settingsDirty && previous) {
      set({ pendingLeave: previous });

      return;
    }

    set((s) => {
      const previous = s.navHistory[s.navHistory.length - 1];

      if (!previous) return {};

      return {
        sidebarSection: previous,
        navHistory: s.navHistory.slice(0, -1),
        zenMode: false,
      };
    });
  },

  setExplorerMode(mode) {
    set({ explorerMode: mode });
  },

  toggleZenMode() {
    set((s) => ({ zenMode: !s.zenMode }));
  },

  setCommandPaletteOpen(open) {
    set({ commandPaletteOpen: open });
  },

  setShortcutsDialogOpen(open) {
    set({ shortcutsDialogOpen: open });
  },

  setRealtimeSession(realtimeSession) {
    set({ realtimeSession });
  },

  setRealtimeTab(realtimeTab) {
    set({ realtimeTab });
  },

  showToast(text, tone = 'info') {
    const id = newId('toast');

    if (toastTimer) clearTimeout(toastTimer);

    set({ toast: { id, text, tone } });

    // Errors stay longer: they are usually longer and need to be read.
    toastTimer = setTimeout(
      () => {
        if (get().toast?.id === id) set({ toast: null });
      },
      tone === 'error' ? ERROR_TOAST_MS : TOAST_MS,
    );
  },
});

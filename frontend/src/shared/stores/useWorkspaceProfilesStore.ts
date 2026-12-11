import { create } from 'zustand';

import type { WorkspaceProfile } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

export const WORKSPACE_COLOR_PRESETS: ReadonlyArray<{
  label: string;
  value: string;
}> = [
  { label: 'Auto', value: '' },
  { label: 'Blue', value: '#2f5fe6' },
  { label: 'Indigo', value: '#4f46e5' },
  { label: 'Flame', value: '#d9480f' },
  { label: 'Emerald', value: '#0b7d62' },
  { label: 'Ocean', value: '#0369a1' },
  { label: 'Berry', value: '#a21caf' },
  { label: 'Rose', value: '#be123c' },
];

const DEFAULT_PROFILE: WorkspaceProfile = {
  id: 'default',
  name: 'Default Workspace',
  color: '',
  createdAt: '',
};

interface WorkspaceProfilesState {
  activeId: string;
  profiles: WorkspaceProfile[];
  loaded: boolean;
  switching: boolean;

  loadProfiles: (transport: WorkspaceTransport) => Promise<void>;
  createAndSwitch: (
    transport: WorkspaceTransport,
    name: string,
    color: string,
  ) => Promise<WorkspaceProfile>;
  updateProfile: (
    transport: WorkspaceTransport,
    id: string,
    name: string,
    color: string,
  ) => Promise<void>;
  switchTo: (transport: WorkspaceTransport, id: string) => Promise<void>;
  deleteProfile: (transport: WorkspaceTransport, id: string) => Promise<void>;
}

/**
 * Real backend-backed workspace registry. Each workspace owns an isolated
 * SQLite database directory and a namespaced keychain secret scope.
 */
export const useWorkspaceProfilesStore = create<WorkspaceProfilesState>()(
  (set, get) => ({
    activeId: DEFAULT_PROFILE.id,
    profiles: [DEFAULT_PROFILE],
    loaded: false,
    switching: false,

    async loadProfiles(transport) {
      const state = await transport.listWorkspaces();
      const profiles =
        state.profiles.length > 0 ? state.profiles : [DEFAULT_PROFILE];
      const activeId = profiles.some((p) => p.id === state.activeId)
        ? state.activeId
        : (profiles[0]?.id ?? DEFAULT_PROFILE.id);

      set({ activeId, profiles, loaded: true });
    },

    async createAndSwitch(transport, name, color) {
      const created = await transport.createWorkspace(name, color);

      set((s) => ({ profiles: [...s.profiles, created] }));
      await get().switchTo(transport, created.id);

      return created;
    },

    async updateProfile(transport, id, name, color) {
      const updated = await transport.updateWorkspace(id, name, color);

      set((s) => ({
        profiles: s.profiles.map((p) => (p.id === id ? updated : p)),
      }));
    },

    async switchTo(transport, id) {
      if (get().switching) return;

      set({ switching: true });
      try {
        const snapshot = await transport.switchWorkspace(id);
        const defaultEnv =
          snapshot.environments.find((e) => !e.isGlobal)?.id ?? '';

        // Clear stale tabs/responses from the previous workspace database.
        useWorkspaceStore.setState((prev) => ({
          snapshot,
          tabs: [],
          closedTabs: [],
          activeTabId: null,
          pendingCloseTabId: null,
          activeEnvId: defaultEnv,
          realtimeSession: null,
          sidebarSection: 'collections',
          cookieJarVersion: prev.cookieJarVersion + 1,
        }));

        set({ activeId: id });
      } finally {
        set({ switching: false });
      }
    },

    async deleteProfile(transport, id) {
      const wasActive = get().activeId === id;
      await transport.deleteWorkspace(id);
      const list = await transport.listWorkspaces();
      const profiles =
        list.profiles.length > 0 ? list.profiles : [DEFAULT_PROFILE];

      set({ activeId: list.activeId, profiles });

      if (!wasActive) return;

      // Refresh active snapshot only when the deleted workspace was active and Go fell back.
      const snapshot = await transport.getWorkspaceSnapshot();
      const defaultEnv =
        snapshot.environments.find((e) => !e.isGlobal)?.id ?? '';
      useWorkspaceStore.setState((prev) => ({
        snapshot,
        tabs: [],
        closedTabs: [],
        activeTabId: null,
        pendingCloseTabId: null,
        activeEnvId: defaultEnv,
        realtimeSession: null,
        sidebarSection: 'collections',
        cookieJarVersion: prev.cookieJarVersion + 1,
      }));
    },
  }),
);

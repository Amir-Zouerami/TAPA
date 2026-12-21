import { create } from 'zustand';

import type { Environment } from '@/shared/types/domain';

interface EnvDraftState {
  /** Unsaved edits per environment id; absence means "no unsaved changes". */
  drafts: Record<string, Environment>;
  selectedId: string;
  setDraft: (env: Environment) => void;
  clearDraft: (envId: string) => void;
  select: (envId: string) => void;
}

/**
 * Module-level store so environment edits survive switching environments,
 * importing `.env` text and navigating to other sidebar sections.
 */
export const useEnvDraftStore = create<EnvDraftState>((set) => ({
  drafts: {},
  selectedId: '',

  setDraft: (env) => {
    set((s) => ({ drafts: { ...s.drafts, [env.id]: env } }));
  },

  clearDraft: (envId) => {
    set((s) => ({
      drafts: Object.fromEntries(
        Object.entries(s.drafts).filter(([id]) => id !== envId),
      ),
    }));
  },

  select: (selectedId) => {
    set({ selectedId });
  },
}));

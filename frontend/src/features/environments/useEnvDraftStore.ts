import { create } from 'zustand';

import type { Collection, Environment } from '@/shared/types/domain';

/** What the Variables page is showing: an environment (or the Globals) or one collection. */
export type VariableScopeRef =
  { kind: 'env'; id: string } | { kind: 'collection'; id: string };

interface EnvDraftState {
  /** Unsaved edits per environment id; absence means "no unsaved changes". */
  drafts: Record<string, Environment>;
  /** Unsaved edits per collection id (its variables and shared headers). */
  collectionDrafts: Record<string, Collection>;
  selected: VariableScopeRef | null;
  setDraft: (env: Environment) => void;
  clearDraft: (envId: string) => void;
  setCollectionDraft: (col: Collection) => void;
  clearCollectionDraft: (colId: string) => void;
  select: (ref: VariableScopeRef) => void;
}

const without = <T>(map: Record<string, T>, key: string): Record<string, T> =>
  Object.fromEntries(Object.entries(map).filter(([id]) => id !== key));

/**
 * Module-level store so edits survive switching between scopes, importing `.env`
 * text and navigating to other sidebar sections.
 */
export const useEnvDraftStore = create<EnvDraftState>((set) => ({
  drafts: {},
  collectionDrafts: {},
  selected: null,

  setDraft: (env) => {
    set((s) => ({ drafts: { ...s.drafts, [env.id]: env } }));
  },

  clearDraft: (envId) => {
    set((s) => ({ drafts: without(s.drafts, envId) }));
  },

  setCollectionDraft: (col) => {
    set((s) => ({
      collectionDrafts: { ...s.collectionDrafts, [col.id]: col },
    }));
  },

  clearCollectionDraft: (colId) => {
    set((s) => ({ collectionDrafts: without(s.collectionDrafts, colId) }));
  },

  select: (selected) => {
    set({ selected });
  },
}));

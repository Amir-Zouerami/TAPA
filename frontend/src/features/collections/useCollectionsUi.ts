import { create } from 'zustand';

import { STARTER_COLLECTION_ID } from './constants';

interface CollectionsUiState {
  filter: string;
  expandedCols: Record<string, boolean>;
  expandedFolders: Record<string, boolean>;
  autoSyncedCols: Record<string, boolean>;
  staleCols: Record<string, boolean>;
  draggingReqId: string | null;
  setFilter: (filter: string) => void;
  setColExpanded: (id: string, open: boolean) => void;
  setFolderExpanded: (id: string, open: boolean) => void;
  markAutoSynced: (id: string) => void;
  setColStale: (id: string, stale: boolean) => void;
  setDragging: (id: string | null) => void;
}

/**
 * Tree UI state (filter, expansion, drag) lives at module level so the tree
 * keeps its shape when the narrow-layout drawer or the section unmounts.
 */
export const useCollectionsUi = create<CollectionsUiState>((set) => ({
  filter: '',
  expandedCols: { [STARTER_COLLECTION_ID]: true },
  expandedFolders: {},
  autoSyncedCols: {},
  staleCols: {},
  draggingReqId: null,

  setFilter: (filter) => {
    set({ filter });
  },

  setColExpanded: (id, open) => {
    set((s) => ({ expandedCols: { ...s.expandedCols, [id]: open } }));
  },

  setFolderExpanded: (id, open) => {
    set((s) => ({ expandedFolders: { ...s.expandedFolders, [id]: open } }));
  },

  markAutoSynced: (id) => {
    set((s) => ({ autoSyncedCols: { ...s.autoSyncedCols, [id]: true } }));
  },

  setColStale: (id, stale) => {
    set((s) => ({ staleCols: { ...s.staleCols, [id]: stale } }));
  },

  setDragging: (id) => {
    set({ draggingReqId: id });
  },
}));

import { create, type StoreApi, type UseBoundStore } from 'zustand';

interface PanelStore<T> {
  draft: T;
  patch: (partial: Partial<T>) => void;
}

/**
 * Creates a module-level store holding one panel's form state. Panels are
 * unmounted when the user switches sub-tabs, so anything the user typed or
 * received lives here instead of in component state.
 */
export function createPanelStore<T extends object>(
  initial: T,
): UseBoundStore<StoreApi<PanelStore<T>>> {
  return create<PanelStore<T>>((set) => ({
    draft: initial,
    patch(partial) {
      set((s) => ({ draft: { ...s.draft, ...partial } }));
    },
  }));
}

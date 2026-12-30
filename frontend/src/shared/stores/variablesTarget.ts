import { create } from 'zustand';

/** Which scope the Variables page should open on next: an environment (or Globals) or a collection. */
export type VariablesTarget =
  { kind: 'env'; id: string } | { kind: 'collection'; id: string };

interface VariablesTargetState {
  target: VariablesTarget | null;
  /** Ask the Variables page to open on a scope; it takes the request when it shows. */
  request: (target: VariablesTarget) => void;
  take: () => VariablesTarget | null;
}

/** A hand-off from anywhere in the app to the Variables page, which lives in another feature. */
export const useVariablesTarget = create<VariablesTargetState>()(
  (set, get) => ({
    target: null,
    request: (target) => {
      set({ target });
    },
    take: () => {
      const target = get().target;
      if (target) set({ target: null });

      return target;
    },
  }),
);

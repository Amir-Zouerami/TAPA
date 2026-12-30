import { create } from 'zustand';

import type { ExecutionResult } from '@/shared/types/domain';

interface ExamplePrompt {
  result: ExecutionResult;
  requestId: string;
}

interface ExamplePromptState {
  /** The response waiting for the user to name it, or null. */
  pending: ExamplePrompt | null;
  ask: (prompt: ExamplePrompt) => void;
  close: () => void;
}

/** Holds the "name this example" question so any Save example button can open it. */
export const useExamplePromptStore = create<ExamplePromptState>()((set) => ({
  pending: null,
  ask: (pending) => {
    set({ pending });
  },
  close: () => {
    set({ pending: null });
  },
}));

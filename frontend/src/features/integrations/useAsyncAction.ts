import { useRef, useState } from 'react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

/**
 * Runs one async action at a time and reports failures as an error toast.
 *
 * Re-entry is rejected through a ref (state updates lag behind a fast
 * double-click), while `pending` drives `disabled`/`aria-busy` on buttons.
 */
export function useAsyncAction() {
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [pending, setPending] = useState(false);
  const inFlight = useRef(false);

  const run = async (errorFallback: string, action: () => Promise<void>) => {
    if (inFlight.current) return;

    inFlight.current = true;
    setPending(true);

    try {
      await action();
    } catch (err) {
      showToast(err instanceof Error ? err.message : errorFallback, 'error');
    } finally {
      inFlight.current = false;
      setPending(false);
    }
  };

  return { run, pending };
}

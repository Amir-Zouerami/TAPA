import { useRef, useEffect } from 'react';

import { useUpdateStore } from '@/shared/stores/useUpdateStore';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

const DAY_MS = 24 * 60 * 60 * 1000;

/**
 * Reads the running version, then asks for a newer release once the workspace
 * has loaded and again every day while TAPA stays open. The backend skips the
 * automatic request when the user turned update checks off, so this never needs
 * to read that setting itself. A release is announced once, not every day.
 */
export function useUpdateCheck(transport: WorkspaceTransport, ready: boolean) {
  const announced = useRef('');

  useEffect(() => {
    if (!ready) return;

    const { loadAppInfo, check } = useUpdateStore.getState();
    void loadAppInfo(transport).catch(() => undefined);

    const run = async () => {
      const status = await check(transport, false);
      if (!status?.available || announced.current === status.latest) return;

      announced.current = status.latest;
      useWorkspaceStore
        .getState()
        .showToast(
          `TAPA ${status.latest} is available. See Settings → Help & about.`,
          'info',
        );
    };

    void run();
    const timer = window.setInterval(() => {
      void run();
    }, DAY_MS);

    return () => {
      window.clearInterval(timer);
    };
  }, [transport, ready]);
}

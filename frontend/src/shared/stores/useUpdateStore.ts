import { create } from 'zustand';

import { errorMessage } from '@/shared/lib/errors';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import type { AppInfo, UpdateStatus } from '@/shared/types/domain';

interface UpdateState {
  app: AppInfo | null;
  status: UpdateStatus | null;
  checking: boolean;
  /** Why the last check failed, or '' when it did not. */
  error: string;
  /** When the last check that reached the release feed finished (ms since epoch). */
  checkedAt: number;

  loadAppInfo: (transport: WorkspaceTransport) => Promise<void>;
  /** Resolves with the status, or null when the check failed or was skipped. */
  check: (
    transport: WorkspaceTransport,
    manual: boolean,
  ) => Promise<UpdateStatus | null>;
}

/** What the About page and the start-up check share: the running version and the newest release. */
export const useUpdateStore = create<UpdateState>()((set, get) => ({
  app: null,
  status: null,
  checking: false,
  error: '',
  checkedAt: 0,

  async loadAppInfo(transport) {
    set({ app: await transport.getAppInfo() });
  },

  async check(transport, manual) {
    if (get().checking) return null;

    set({ checking: true, error: manual ? '' : get().error });
    try {
      const status = await transport.checkForUpdates(manual);

      if (status.skipped) {
        set({ checking: false });
        return null;
      }

      set({ status, checking: false, error: '', checkedAt: Date.now() });
      return status;
    } catch (err) {
      set({
        checking: false,
        error: errorMessage(err, 'Could not check for updates'),
      });
      return null;
    }
  },
}));

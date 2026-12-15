import type { WorkspaceTransport } from '@/shared/ports/transport';

import { syncTransport } from './transport/sync';
import { importsTransport } from './transport/imports';
import { requestsTransport } from './transport/requests';
import { realtimeTransport } from './transport/realtime';
import { workspaceTransport } from './transport/workspace';

/**
 * Production Wails v3 transport mapping generated Go service methods to clean
 * domain types. Each domain lives in its own module under `./transport`; the
 * spread type-checks that together they cover the whole port, so a method
 * added to the port but implemented nowhere fails compilation.
 */
export const wailsTransport: WorkspaceTransport = {
  ...requestsTransport,
  ...workspaceTransport,
  ...importsTransport,
  ...syncTransport,
  ...realtimeTransport,
};

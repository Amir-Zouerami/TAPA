import { Events } from '@wailsio/runtime';

export type ChangeTopic =
  | 'collections'
  | 'requests'
  | 'environments'
  | 'history'
  | 'settings'
  | 'workspaces'
  | 'agents';

export interface ChangeEvent {
  topic: ChangeTopic;
  workspaceId?: string;
  entityId?: string;
  action?: string;
  source?: string;
}

/**
 * Subscribes to backend domain change events emitted over Wails so edits made
 * by MCP/IPC clients appear in the open window without a reload. Returns an
 * unsubscribe function safe to call from a React effect cleanup.
 */
export function subscribeChangeEvents(
  handler: (event: ChangeEvent) => void,
): () => void {
  try {
    return Events.On('tapa:change', (ev) => {
      const payload = ev.data as ChangeEvent | undefined;
      if (payload && typeof payload.topic === 'string') {
        handler(payload);
      }
    });
  } catch {
    // Running outside a Wails host (e.g. unit tests / preview harness).
    return () => undefined;
  }
}

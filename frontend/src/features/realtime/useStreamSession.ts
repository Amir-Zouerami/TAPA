import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type { StreamSession, RealtimeProtocol } from '@/shared/types/domain';

import { useRealtimeStore } from './useRealtimeStore';

/**
 * Connection lifecycle shared by the four stream protocols. Only the session
 * of the given protocol is replaced on connect, so other protocols stay up.
 * Every action reports failures as a toast and never rejects.
 */
export function useStreamSession(protocol: RealtimeProtocol, label: string) {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const session = useRealtimeStore((s) => s.sessions[protocol]) ?? null;
  const setSession = useRealtimeStore((s) => s.setSession);

  const [connecting, setConnecting] = useState(false);

  const connected = Boolean(session?.connected);

  const connect = async (
    open: (t: WorkspaceTransport) => Promise<StreamSession>,
  ) => {
    if (!transport || connecting) return;

    setConnecting(true);

    try {
      if (session?.connected) {
        await transport.disconnectStream(session.id).catch(() => undefined);
      }

      setSession(await open(transport));
    } catch (err) {
      showToast(errorMessage(err, `${label} connection failed`), 'error');
    } finally {
      setConnecting(false);
    }
  };

  const disconnect = async () => {
    if (!transport || !session) return;

    try {
      setSession(await transport.disconnectStream(session.id));
    } catch (err) {
      showToast(errorMessage(err, `${label} disconnect failed`), 'error');
    }
  };

  /** Runs a session-scoped action (send, publish, ...) and stores its result. */
  const act = async (
    run: (t: WorkspaceTransport, sessionId: string) => Promise<StreamSession>,
    failure: string,
  ) => {
    if (!transport || !session?.connected) return;

    try {
      setSession(await run(transport, session.id));
    } catch (err) {
      showToast(errorMessage(err, failure), 'error');
    }
  };

  return { session, connected, connecting, connect, disconnect, act };
}

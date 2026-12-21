import { useEffect } from 'react';
import { useShallow } from 'zustand/react/shallow';

import { errorMessage } from '@/shared/lib/errors';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { startPolling } from './polling';
import { STREAM_POLL_MS } from './constants';
import { useRealtimeStore } from './useRealtimeStore';

/**
 * Polls every connected stream session while the realtime view is mounted.
 * A session whose poll keeps failing is marked disconnected with the error,
 * so the UI stops claiming it is live. On unmount the live connections are
 * closed (nothing would collect their events) and shown as disconnected when
 * the user returns.
 *
 * Each tick asks only for the events after the ones already held, so a busy
 * stream no longer re-sends its whole log every interval.
 */
export function useStreamPolling() {
  const transport = useWorkspaceStore((s) => s.transport);

  const liveKey = useRealtimeStore(
    useShallow((s) =>
      Object.values(s.sessions)
        .filter((session) => session.connected)
        .map((session) => `${session.protocol}:${session.id}`),
    ),
  ).join('|');

  useEffect(() => {
    if (!transport || liveKey === '') return;

    const stops = liveKey.split('|').map((entry) => {
      const sep = entry.indexOf(':');
      const protocol = entry.slice(0, sep);
      const id = entry.slice(sep + 1);

      return startPolling({
        intervalMs: STREAM_POLL_MS,
        fetch: () => {
          const held = Object.values(useRealtimeStore.getState().sessions).find(
            (candidate) => candidate.id === id,
          );
          const since = held?.eventCount ?? 0;

          return transport.getStreamUpdates(id, since);
        },
        onValue: (delta) => {
          useRealtimeStore.getState().applyDelta(delta);
        },
        onGiveUp: (err) => {
          const known = useRealtimeStore.getState().sessions;
          const match = Object.values(known).find((s) => s.id === id);

          if (match && match.protocol === protocol) {
            useRealtimeStore
              .getState()
              .markLost(
                match.protocol,
                id,
                errorMessage(err, 'Lost connection to the session'),
              );
          }
        },
      });
    });

    return () => {
      stops.forEach((stop) => {
        stop();
      });
    };
  }, [transport, liveKey]);

  useEffect(() => {
    return () => {
      const { sessions, markAllDisconnected } = useRealtimeStore.getState();
      const live = Object.values(sessions).filter((s) => s.connected);

      if (live.length === 0 || !transport) return;

      markAllDisconnected();

      live.forEach((s) => {
        void transport.disconnectStream(s.id).catch(() => undefined);
      });
    };
  }, [transport]);
}

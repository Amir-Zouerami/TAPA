import type { StreamSession, RealtimeProtocol } from '@/shared/types/domain';

export type SessionMap = Partial<Record<RealtimeProtocol, StreamSession>>;

/**
 * Cheap change detection for polled sessions: the backend caps the log, so a
 * differing count, last event id, connection flag or error means new content.
 */
export function sessionChanged(
  prev: StreamSession | undefined,
  next: StreamSession,
): boolean {
  if (!prev) return true;

  return (
    prev.id !== next.id ||
    prev.connected !== next.connected ||
    prev.error !== next.error ||
    prev.eventCount !== next.eventCount ||
    prev.events.length !== next.events.length ||
    prev.events[prev.events.length - 1]?.id !==
      next.events[next.events.length - 1]?.id
  );
}

/**
 * Applies a polled snapshot only if it still belongs to the session currently
 * held for that protocol (a late reply must not resurrect a replaced one) and
 * actually differs, so unchanged ticks do not re-render the log.
 */
export function applyPolled(
  sessions: SessionMap,
  next: StreamSession,
): SessionMap {
  const current = sessions[next.protocol];

  if (current?.id !== next.id || !sessionChanged(current, next)) {
    return sessions;
  }

  return { ...sessions, [next.protocol]: next };
}

/** The backend keeps this many events per session; the merged log is capped the same way. */
export const MAX_SESSION_EVENTS = 500;

/**
 * Merges an incremental poll (only the events logged after what the caller
 * already held) into the current session. Events already present, because a
 * send reply carried a fuller snapshot in the meantime, are skipped by number,
 * and a reply older than what is held is ignored.
 */
export function applyDelta(
  sessions: SessionMap,
  delta: StreamSession,
): SessionMap {
  const current = sessions[delta.protocol];

  if (current?.id !== delta.id || delta.eventCount < current.eventCount) {
    return sessions;
  }

  const firstNumber = delta.eventCount - delta.events.length;
  const already = Math.max(0, current.eventCount - firstNumber);
  const added = delta.events.slice(already);

  const unchanged =
    added.length === 0 &&
    current.connected === delta.connected &&
    current.error === delta.error;

  if (unchanged) return sessions;

  const events = current.events.concat(added);

  return {
    ...sessions,
    [delta.protocol]: {
      ...current,
      connected: delta.connected,
      error: delta.error,
      eventCount: delta.eventCount,
      events:
        events.length > MAX_SESSION_EVENTS
          ? events.slice(events.length - MAX_SESSION_EVENTS)
          : events,
    },
  };
}

/** Marks a session as lost (poll gave up) while keeping its event log. */
export function markLost(
  sessions: SessionMap,
  protocol: RealtimeProtocol,
  id: string,
  message: string,
): SessionMap {
  const current = sessions[protocol];

  if (current?.id !== id) return sessions;

  return {
    ...sessions,
    [protocol]: { ...current, connected: false, error: message },
  };
}

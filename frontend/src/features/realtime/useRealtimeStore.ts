import { create } from 'zustand';

import type { StreamSession, RealtimeProtocol } from '@/shared/types/domain';

import {
  markLost,
  applyDelta,
  applyPolled,
  type SessionMap,
} from './sessionState';

interface RealtimeSessionsState {
  sessions: SessionMap;
  setSession: (session: StreamSession) => void;
  applyPolled: (session: StreamSession) => void;
  applyDelta: (delta: StreamSession) => void;
  markLost: (protocol: RealtimeProtocol, id: string, message: string) => void;
  markAllDisconnected: () => void;
}

/**
 * One session slot per protocol, so WebSocket, SSE, MQTT and Socket.IO can be
 * connected at the same time. Lives at module level so event logs survive
 * switching realtime sub-tabs.
 */
export const useRealtimeStore = create<RealtimeSessionsState>((set) => ({
  sessions: {},

  setSession(session) {
    set((s) => ({ sessions: { ...s.sessions, [session.protocol]: session } }));
  },

  applyPolled(session) {
    set((s) => {
      const sessions = applyPolled(s.sessions, session);

      return sessions === s.sessions ? s : { sessions };
    });
  },

  applyDelta(delta) {
    set((s) => {
      const sessions = applyDelta(s.sessions, delta);

      return sessions === s.sessions ? s : { sessions };
    });
  },

  markLost(protocol, id, message) {
    set((s) => {
      const sessions = markLost(s.sessions, protocol, id, message);

      return sessions === s.sessions ? s : { sessions };
    });
  },

  markAllDisconnected() {
    set((s) => {
      const next: SessionMap = {};

      for (const session of Object.values(s.sessions)) {
        next[session.protocol] = { ...session, connected: false };
      }

      return { sessions: next };
    });
  },
}));

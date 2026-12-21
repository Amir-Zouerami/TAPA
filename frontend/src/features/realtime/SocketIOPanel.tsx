import { Play, Send, Square } from 'lucide-react';

import { createPanelStore } from './panelStore';
import { StreamEventLog } from './StreamEventLog';
import { useStreamSession } from './useStreamSession';
import { InsecureTlsToggle } from './InsecureTlsToggle';
import {
  cardClass,
  inputClass,
  dangerButtonClass,
  primaryButtonClass,
} from './classes';

const useSocketIoDraft = createPanelStore({
  url: 'http://localhost:3000',
  insecureTls: false,
  namespace: '/',
  authJson: '',
  eventName: 'message',
  payload: '{"hello":"socket.io"}',
});

/**
 * Socket.IO v4 client panel: connect to a namespace with an optional JSON auth
 * payload, emit named events, and watch incoming events in the session log.
 */
export function SocketIOPanel() {
  const { draft, patch } = useSocketIoDraft();
  const { session, connected, connecting, connect, disconnect, act } =
    useStreamSession('socketio', 'Socket.IO');

  const url = draft.url.trim();
  const eventName = draft.eventName.trim();

  return (
    <div className="flex flex-1 flex-col gap-3 overflow-hidden p-4">
      <div className={`grid grid-cols-1 gap-2 p-3 sm:grid-cols-5 ${cardClass}`}>
        <input
          type="text"
          value={draft.url}
          onChange={(e) => {
            patch({ url: e.target.value });
          }}
          placeholder="http://localhost:3000"
          aria-label="Socket.IO server URL"
          className={`sm:col-span-2 ${inputClass}`}
        />

        <input
          type="text"
          value={draft.namespace}
          onChange={(e) => {
            patch({ namespace: e.target.value });
          }}
          placeholder="Namespace (/)"
          aria-label="Socket.IO namespace"
          className={inputClass}
        />

        <input
          type="text"
          value={draft.authJson}
          onChange={(e) => {
            patch({ authJson: e.target.value });
          }}
          placeholder='Auth JSON (opt) {"token":"…"}'
          aria-label="Socket.IO auth payload"
          autoComplete="off"
          className={inputClass}
        />

        {connected ? (
          <button
            type="button"
            onClick={() => {
              void disconnect();
            }}
            className={dangerButtonClass}
          >
            <Square className="h-3.5 w-3.5" />
            Disconnect
          </button>
        ) : (
          <button
            type="button"
            disabled={connecting || !url}
            aria-busy={connecting}
            onClick={() => {
              void connect((t) =>
                t.connectSocketIo(
                  url,
                  draft.namespace.trim(),
                  draft.authJson.trim(),
                  {},
                  draft.insecureTls,
                ),
              );
            }}
            className={primaryButtonClass}
          >
            <Play className="h-3.5 w-3.5" />
            {connecting ? 'Connecting...' : 'Connect'}
          </button>
        )}
      </div>

      <div className={`flex flex-wrap items-center gap-2 p-2.5 ${cardClass}`}>
        <input
          type="text"
          value={draft.eventName}
          onChange={(e) => {
            patch({ eventName: e.target.value });
          }}
          placeholder="Event name"
          aria-label="Socket.IO event name"
          className={`w-40 ${inputClass}`}
        />

        <input
          type="text"
          value={draft.payload}
          onChange={(e) => {
            patch({ payload: e.target.value });
          }}
          placeholder="Payload (JSON or text)"
          aria-label="Socket.IO payload"
          className={`min-w-[200px] flex-1 ${inputClass}`}
        />

        <button
          type="button"
          disabled={!connected || !eventName}
          onClick={() => {
            void act(
              (t, id) => t.emitSocketIo(id, eventName, draft.payload),
              'Socket.IO emit failed',
            );
          }}
          className={primaryButtonClass}
        >
          <Send className="h-3.5 w-3.5" />
          Emit
        </button>
      </div>

      <InsecureTlsToggle
        checked={draft.insecureTls}
        onChange={(insecureTls) => {
          patch({ insecureTls });
        }}
      />

      <StreamEventLog
        session={session}
        emptyLabel="Connect to a Socket.IO v4 server to emit and receive events."
        errorPrefix="Socket.IO error"
      />
    </div>
  );
}

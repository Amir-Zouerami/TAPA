import { Play, Send, Square } from 'lucide-react';

import { createPanelStore } from './panelStore';
import { StreamEventLog } from './StreamEventLog';
import { useStreamSession } from './useStreamSession';
import { InsecureTlsToggle } from './InsecureTlsToggle';
import {
  inputClass,
  dangerButtonClass,
  primaryButtonClass,
  secondaryButtonClass,
} from './classes';

const useWebSocketDraft = createPanelStore({
  url: '',
  insecureTls: false,
  payload: '{"hello":"tapa"}',
});

/**
 * WebSocket (WS/WSS) client: connect, send text frames and watch the log.
 */
export function WebSocketPanel() {
  const { draft, patch } = useWebSocketDraft();
  const { session, connected, connecting, connect, disconnect, act } =
    useStreamSession('websocket', 'WebSocket');

  const url = draft.url.trim();

  return (
    <div className="flex flex-1 flex-col gap-3 overflow-hidden p-4">
      <div className="flex items-center gap-2">
        <input
          type="text"
          value={draft.url}
          onChange={(e) => {
            patch({ url: e.target.value });
          }}
          placeholder="wss://api.example.com/socket"
          aria-label="WebSocket URL"
          className={`flex-1 py-2 ${inputClass}`}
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
            disabled={!url || connecting}
            onClick={() => {
              void connect((t) =>
                t.connectWebSocket(url, {}, draft.insecureTls),
              );
            }}
            className={primaryButtonClass}
          >
            <Play className="h-3.5 w-3.5" />
            {connecting ? 'Connecting...' : 'Connect'}
          </button>
        )}
      </div>

      <InsecureTlsToggle
        checked={draft.insecureTls}
        onChange={(insecureTls) => {
          patch({ insecureTls });
        }}
      />

      <div className="flex gap-2">
        <textarea
          rows={2}
          value={draft.payload}
          onChange={(e) => {
            patch({ payload: e.target.value });
          }}
          placeholder="Message payload (JSON or text)"
          aria-label="WebSocket message payload"
          className={`flex-1 ${inputClass}`}
        />

        <button
          type="button"
          disabled={!connected || !draft.payload}
          onClick={() => {
            void act(
              (t, id) => t.sendWebSocket(id, draft.payload),
              'Send failed',
            );
          }}
          className={secondaryButtonClass}
        >
          <Send className="h-3.5 w-3.5" />
          Send
        </button>
      </div>

      <StreamEventLog
        session={session}
        emptyLabel="Connect to a WebSocket server to see frames."
        errorPrefix="Stream error"
      />
    </div>
  );
}

import { Play, Square } from 'lucide-react';

import { createPanelStore } from './panelStore';
import { StreamEventLog } from './StreamEventLog';
import { useStreamSession } from './useStreamSession';
import { InsecureTlsToggle } from './InsecureTlsToggle';
import { inputClass, dangerButtonClass, primaryButtonClass } from './classes';

const useSseDraft = createPanelStore({ url: '', insecureTls: false });

/**
 * Server-Sent Events client: subscribe to a URL and watch typed events.
 */
export function SsePanel() {
  const { draft, patch } = useSseDraft();
  const { session, connected, connecting, connect, disconnect } =
    useStreamSession('sse', 'SSE');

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
          placeholder="https://api.example.com/events"
          aria-label="SSE URL"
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
            Stop Stream
          </button>
        ) : (
          <button
            type="button"
            disabled={!url || connecting}
            onClick={() => {
              void connect((t) => t.connectSse(url, {}, draft.insecureTls));
            }}
            className={primaryButtonClass}
          >
            <Play className="h-3.5 w-3.5" />
            {connecting ? 'Connecting...' : 'Subscribe'}
          </button>
        )}
      </div>

      <InsecureTlsToggle
        checked={draft.insecureTls}
        onChange={(insecureTls) => {
          patch({ insecureTls });
        }}
      />

      <StreamEventLog
        session={session}
        emptyLabel="Subscribe to an SSE endpoint to see events."
        errorPrefix="Stream error"
        variant="event"
      />
    </div>
  );
}

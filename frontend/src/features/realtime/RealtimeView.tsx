import { type ReactNode, type KeyboardEvent } from 'react';
import {
  Cpu,
  Rss,
  Plug,
  Radio,
  Server,
  Network,
  Antenna,
  Activity,
} from 'lucide-react';

import {
  useWorkspaceStore,
  type RealtimeSubTab,
} from '@/shared/stores/useWorkspaceStore';

import { SsePanel } from './SsePanel';
import { GRPCPanel } from './GRPCPanel';
import { MQTTPanel } from './MQTTPanel';
import { LoadTestPanel } from './LoadTestPanel';
import { SocketIOPanel } from './SocketIOPanel';
import { WebSocketPanel } from './WebSocketPanel';
import { useLoadTestStore } from './loadTestStore';
import { MockServerPanel } from './MockServerPanel';
import { useStreamPolling } from './useStreamPolling';
import { CaptureProxyPanel } from './CaptureProxyPanel';

const TABS = [
  ['websocket', 'WebSockets (WS / WSS)', Radio],
  ['sse', 'Server-Sent Events (SSE)', Rss],
  ['mqtt', 'MQTT 5.0', Antenna],
  ['socketio', 'Socket.IO', Plug],
  ['grpc', 'gRPC Client', Cpu],
  ['mock', 'Local Mock Server', Server],
  ['load', 'Load & Stress Test', Activity],
  ['proxy', 'HTTP Capture Proxy', Network],
] as const satisfies readonly (readonly [RealtimeSubTab, string, unknown])[];

const PANELS: Record<RealtimeSubTab, () => ReactNode> = {
  websocket: WebSocketPanel,
  sse: SsePanel,
  mqtt: MQTTPanel,
  socketio: SocketIOPanel,
  grpc: GRPCPanel,
  mock: MockServerPanel,
  load: LoadTestPanel,
  proxy: CaptureProxyPanel,
};

/**
 * Realtime workbench hosting eight tools: WebSocket, SSE, MQTT, Socket.IO,
 * gRPC, the local mock server, load testing and the capture proxy. Each panel
 * keeps its state in a module-level store, so switching sub-tabs is lossless.
 */
export function RealtimeView() {
  const tab = useWorkspaceStore((s) => s.realtimeTab);
  const setTab = useWorkspaceStore((s) => s.setRealtimeTab);
  const loadRunning = useLoadTestStore((s) => s.draft.runningExecId !== null);

  useStreamPolling();

  const Panel = PANELS[tab];

  const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;

    if (step === 0) return;

    e.preventDefault();

    const index = TABS.findIndex(([id]) => id === tab);
    const next = TABS[(index + step + TABS.length) % TABS.length];

    if (!next) return;

    setTab(next[0]);
    document.getElementById(`realtime-tab-${next[0]}`)?.focus();
  };

  return (
    <div className="flex h-full flex-col overflow-hidden bg-surface">
      <div className="px-[26px] pt-6 pb-2">
        <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
          Activity
        </span>
        <h1 className="mt-0.5 text-[26px] font-extrabold tracking-[-0.025em] text-ink">
          Streams &amp; Mock
        </h1>
        <p className="mt-1 max-w-[640px] text-[13.5px] text-muted">
          WebSocket, SSE, Socket.IO, MQTT and gRPC clients, plus a mock server,
          a capture proxy and a load tester.
        </p>
      </div>

      <div
        role="tablist"
        aria-label="Realtime tools"
        onKeyDown={handleKeyDown}
        className="flex items-center gap-1 overflow-x-auto border-b border-line px-[26px] whitespace-nowrap"
      >
        {TABS.map(([id, label, Icon]) => {
          const active = tab === id;
          return (
            <button
              key={id}
              id={`realtime-tab-${id}`}
              type="button"
              role="tab"
              aria-selected={active}
              aria-controls="realtime-panel"
              tabIndex={active ? 0 : -1}
              onClick={() => {
                setTab(id);
              }}
              className={`inline-flex shrink-0 items-center gap-1.5 px-3 py-2.5 text-[12.5px] transition-colors focus-visible:outline-none ${
                active
                  ? 'font-bold text-ink shadow-[inset_0_-2px_0_var(--cl-accent)]'
                  : 'font-semibold text-muted hover:text-ink'
              }`}
            >
              <Icon className="h-3.5 w-3.5" aria-hidden="true" />
              {label}
              {id === 'load' && loadRunning && (
                <span
                  className="h-1.5 w-1.5 rounded-full bg-ok"
                  role="img"
                  aria-label="Test running"
                />
              )}
            </button>
          );
        })}
      </div>

      <div
        id="realtime-panel"
        role="tabpanel"
        aria-labelledby={`realtime-tab-${tab}`}
        className="flex min-h-0 flex-1 flex-col overflow-hidden"
      >
        <Panel />
      </div>
    </div>
  );
}

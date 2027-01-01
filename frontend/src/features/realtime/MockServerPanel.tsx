import { useEffect } from 'react';
import { Play, Square } from 'lucide-react';

import { FieldLabel } from '@/shared/ui/Field';
import { ActionButton } from '@/shared/ui/Button';
import { errorMessage } from '@/shared/lib/errors';
import { inputClassName } from '@/shared/ui/Input';
import { EmptyState } from '@/shared/ui/EmptyState';
import { NumberInput } from '@/shared/ui/NumberInput';
import type { MockServerStatus } from '@/shared/types/domain';
import { toneText, statusToneClass } from '@/shared/ui/toneStyles';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { startPolling } from './polling';
import { VirtualRows } from './VirtualRows';
import { createPanelStore } from './panelStore';
import { MAX_PORT, MOCK_POLL_MS, DEFAULT_MOCK_PORT } from './constants';

const useMockDraft = createPanelStore<{
  port: number;
  status: MockServerStatus | null;
}>({ port: DEFAULT_MOCK_PORT, status: null });

/**
 * Controls for the local example-backed mock server plus its live hit log.
 * Status is polled only while the server runs, and polling stops after
 * repeated failures instead of retrying forever.
 */
export function MockServerPanel() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const { draft, patch } = useMockDraft();

  const { status, port } = draft;
  const running = Boolean(status?.running);

  useEffect(() => {
    if (!transport) return;

    let active = true;

    transport
      .getMockServerStatus()
      .then((next) => {
        if (active) patch({ status: next });
      })
      .catch((err: unknown) => {
        showToast(errorMessage(err, 'Mock server status failed'), 'error');
      });

    return () => {
      active = false;
    };
  }, [transport, patch, showToast]);

  useEffect(() => {
    if (!transport || !running) return;

    return startPolling({
      intervalMs: MOCK_POLL_MS,
      fetch: () => transport.getMockServerStatus(),
      onValue: (next) => {
        patch({ status: next });
      },
      onGiveUp: (err) => {
        showToast(errorMessage(err, 'Lost the mock server'), 'error');
      },
    });
  }, [transport, running, patch, showToast]);

  const toggle = async (start: boolean) => {
    if (!transport) return;

    try {
      const next = start
        ? await transport.startMockServer(port)
        : await transport.stopMockServer();

      patch({ status: next });
    } catch (err) {
      showToast(
        errorMessage(
          err,
          start ? 'Failed to start mock server' : 'Failed to stop mock server',
        ),
        'error',
      );
    }
  };

  const logs = status?.logs ?? [];

  return (
    <div className="flex flex-1 flex-col gap-4 overflow-hidden p-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line bg-surface p-4">
        <div>
          <h3 className="text-sm font-semibold text-ink">
            Local Example-Backed Mock Server
          </h3>
          <p className="text-xs text-subtle">
            Routes incoming HTTP requests to saved Request Examples across your
            workspace.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <FieldLabel variant="inlineXs">
            Port
            <NumberInput
              value={port}
              min={0}
              max={MAX_PORT}
              label="Mock server port"
              onCommit={(next) => {
                patch({ port: next });
              }}
              className={`w-20 ${inputClassName('compact')}`}
            />
          </FieldLabel>

          {running ? (
            <ActionButton
              tone="danger"
              onClick={() => {
                void toggle(false);
              }}
            >
              <Square className="h-3.5 w-3.5" />
              Stop
            </ActionButton>
          ) : (
            <ActionButton
              tone="primary"
              onClick={() => {
                void toggle(true);
              }}
            >
              <Play className="h-3.5 w-3.5" />
              Start Mock Server
            </ActionButton>
          )}
        </div>
      </div>

      {status && (
        <div className="flex items-center gap-4 rounded-md border border-line bg-surface px-4 py-2 font-mono text-xs">
          <span className={running ? toneText.ok : 'text-subtle'}>
            {running ? 'RUNNING' : 'STOPPED'}
          </span>

          {running && (
            <>
              <span className="text-ink">{status.baseUrl}</span>
              <span className="text-muted">
                {status.routeCount} routes active
              </span>
            </>
          )}
        </div>
      )}

      <div className="flex min-h-0 flex-1 flex-col rounded-lg border border-line bg-surface p-3 font-mono text-xs">
        {logs.length === 0 ? (
          <EmptyState variant="centeredSm">
            No incoming mock requests recorded yet.
          </EmptyState>
        ) : (
          <VirtualRows
            items={logs}
            getKey={(log) => log.id}
            label="Mock server requests"
            renderRow={(log) => (
              <div className="flex items-center justify-between border-b border-line/60 py-1.5">
                <span>
                  <strong className={`mr-2 ${toneText.warn}`}>
                    {log.method}
                  </strong>
                  <span className="text-ink">{log.path}</span>
                </span>

                <span className={statusToneClass(log.statusCode)}>
                  HTTP {log.statusCode}
                </span>
              </div>
            )}
          />
        )}
      </div>
    </div>
  );
}

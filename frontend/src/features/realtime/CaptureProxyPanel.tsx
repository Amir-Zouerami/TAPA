import { useEffect } from 'react';
import {
  Copy,
  Play,
  Trash2,
  Square,
  FolderPlus,
  ExternalLink,
} from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { MethodBadge } from '@/shared/ui/MethodBadge';
import { NumberInput } from '@/shared/ui/NumberInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type {
  CaptureProxyStatus,
  CapturedTrafficEntry,
} from '@/shared/types/domain';

import { startPolling } from './polling';
import { VirtualRows } from './VirtualRows';
import { scrubCapturedHeaders } from './scrub';
import { createPanelStore } from './panelStore';
import { MAX_PORT, PROXY_POLL_MS, DEFAULT_PROXY_PORT } from './constants';
import {
  captureTabId,
  proxyStatusChanged,
  resolveCollectionId,
} from './proxyState';
import {
  inputClass,
  statusToneClass,
  dangerButtonClass,
  primaryButtonClass,
  secondaryButtonClass,
} from './classes';

const useProxyDraft = createPanelStore<{
  port: number;
  status: CaptureProxyStatus | null;
  selectedIds: Record<string, boolean>;
  targetCollectionId: string;
  scrub: boolean;
  importing: boolean;
}>({
  port: DEFAULT_PROXY_PORT,
  status: null,
  selectedIds: {},
  targetCollectionId: '',
  scrub: true,
  importing: false,
});

/**
 * Local HTTP Capture Proxy panel for recording live browser, curl, CLI, or mobile traffic
 * via HTTP_PROXY and importing captured requests directly into TAPA collections.
 */
export function CaptureProxyPanel() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const { draft, patch } = useProxyDraft();

  const { port, status, selectedIds, scrub, importing } = draft;

  const effectiveCollectionId = resolveCollectionId(
    snapshot?.collections ?? [],
    draft.targetCollectionId,
  );
  const running = Boolean(status?.running);

  useEffect(() => {
    if (!transport) return;

    let active = true;

    transport
      .getCaptureProxyStatus()
      .then((next) => {
        if (active) patch({ status: next });
      })
      .catch((err: unknown) => {
        showToast(errorMessage(err, 'Capture proxy status failed'), 'error');
      });

    return () => {
      active = false;
    };
  }, [transport, patch, showToast]);

  useEffect(() => {
    if (!transport || !running) return;

    return startPolling({
      intervalMs: PROXY_POLL_MS,
      fetch: () => transport.getCaptureProxyStatus(),
      onValue: (next) => {
        if (proxyStatusChanged(useProxyDraft.getState().draft.status, next)) {
          patch({ status: next });
        }
      },
      onGiveUp: (err) => {
        showToast(errorMessage(err, 'Lost the capture proxy'), 'error');
      },
    });
  }, [transport, running, patch, showToast]);

  /** Runs a status-returning proxy call, reporting failures as a toast. */
  const run = async (
    call: (t: NonNullable<typeof transport>) => Promise<CaptureProxyStatus>,
    failure: string,
    onOk?: (next: CaptureProxyStatus) => void,
  ) => {
    if (!transport) return;

    try {
      const next = await call(transport);

      patch({ status: next });
      onOk?.(next);
    } catch (err) {
      showToast(errorMessage(err, failure), 'error');
    }
  };

  const handleImportSelected = async () => {
    if (!transport || !status || importing) return;

    const picked = Object.entries(selectedIds)
      .filter(([, checked]) => checked)
      .map(([id]) => id);

    if (picked.length === 0) {
      showToast('Select at least one captured HTTP entry first', 'info');
      return;
    }

    patch({ importing: true });

    try {
      const count = await transport.importCapturedTraffic(
        picked,
        effectiveCollectionId,
      );

      await refreshSnapshot();

      patch({ selectedIds: {} });
      showToast(`Imported ${String(count)} captured requests`, 'success');
    } catch (err) {
      showToast(
        errorMessage(err, 'Failed importing captured requests'),
        'error',
      );
    } finally {
      patch({ importing: false });
    }
  };

  const handleOpenEntry = (entry: CapturedTrafficEntry) => {
    openRequestTab(
      normalizeHttpRequest(
        {
          id: captureTabId(entry.id),
          collectionId: effectiveCollectionId,
          name: `${entry.method} ${entry.url}`,
          method: entry.method,
          url: entry.url,
          headers: scrub ? scrubCapturedHeaders(entry.headers) : entry.headers,
          body: entry.body,
          bodyFormat: entry.body.trim().startsWith('{') ? 'json' : 'raw',
        },
        snapshot?.settings,
      ),
    );
  };

  const entries = status?.entries ?? [];

  return (
    <div className="flex flex-1 flex-col gap-3 overflow-hidden p-4 text-xs">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line bg-surface p-4">
        <div>
          <h3 className="text-sm font-semibold text-ink">
            HTTP Interceptor / Capture Proxy
          </h3>
          <p className="text-subtle">
            Point any browser, CLI, or SDK at{' '}
            <code className="text-ink">
              HTTP_PROXY={status?.baseUrl || `http://127.0.0.1:${String(port)}`}
            </code>{' '}
            to record requests cleanly.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <label className="flex items-center gap-1.5 text-muted">
            Port
            <NumberInput
              value={port}
              min={0}
              max={MAX_PORT}
              label="Capture proxy port"
              onCommit={(next) => {
                patch({ port: next });
              }}
              className={`w-20 ${inputClass}`}
            />
          </label>

          {status?.running ? (
            <>
              <button
                type="button"
                onClick={() => {
                  void copyTextToClipboard(
                    `export HTTP_PROXY=${status.baseUrl}`,
                  ).then((ok) => {
                    showToast(
                      ok
                        ? 'Copied HTTP_PROXY export command'
                        : 'Clipboard copy failed',
                      ok ? 'success' : 'error',
                    );
                  });
                }}
                className={secondaryButtonClass}
              >
                <Copy className="h-3.5 w-3.5" />
                Copy Env
              </button>

              <button
                type="button"
                onClick={() => {
                  void run(
                    (t) => t.stopCaptureProxy(),
                    'Failed to stop capture proxy',
                    () => {
                      showToast('Stopped capture proxy', 'info');
                    },
                  );
                }}
                className={dangerButtonClass}
              >
                <Square className="h-3.5 w-3.5" />
                Stop
              </button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => {
                void run(
                  (t) => t.startCaptureProxy(port),
                  'Failed to start capture proxy',
                  (next) => {
                    showToast(
                      `Capture proxy listening on ${next.baseUrl}`,
                      'success',
                    );
                  },
                );
              }}
              className={primaryButtonClass}
            >
              <Play className="h-3.5 w-3.5" />
              Start Proxy
            </button>
          )}
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <CustomSelect
            ariaLabel="Target Import Collection"
            value={effectiveCollectionId}
            options={(snapshot?.collections ?? []).map((c) => ({
              value: c.id,
              label: `Into: ${c.name}`,
            }))}
            onChange={(targetCollectionId) => {
              patch({ targetCollectionId });
            }}
            className="min-w-[180px]"
            menuMinWidth="220px"
          />

          <button
            type="button"
            disabled={importing}
            aria-busy={importing}
            onClick={() => {
              void handleImportSelected();
            }}
            className={secondaryButtonClass}
          >
            <FolderPlus className="h-3.5 w-3.5" />
            Save Selected
          </button>

          <label className="flex items-center gap-1.5 text-muted">
            <input
              type="checkbox"
              checked={scrub}
              onChange={(e) => {
                patch({ scrub: e.target.checked });
              }}
              className="accent-accent"
            />
            Redact credentials when inspecting
          </label>
        </div>

        <button
          type="button"
          onClick={() => {
            void run(
              (t) => t.clearCaptureProxy(),
              'Failed to clear captured logs',
              () => {
                patch({ selectedIds: {} });
              },
            );
          }}
          className="inline-flex items-center gap-1 rounded border border-line px-2.5 py-1 text-subtle hover:text-danger-ink focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none"
        >
          <Trash2 className="h-3.5 w-3.5" />
          Clear ({entries.length})
        </button>
      </div>

      <div className="flex min-h-0 flex-1 flex-col rounded-lg border border-line bg-surface p-2 font-mono">
        {entries.length === 0 ? (
          <div className="p-8 text-center text-subtle">
            No proxied requests captured yet.
          </div>
        ) : (
          <VirtualRows
            items={entries}
            getKey={(entry) => entry.id}
            label="Captured requests"
            renderRow={(entry) => (
              <div className="flex items-center justify-between gap-3 border-b border-line/60 px-2 py-1.5 hover:bg-sunken/50">
                <div className="flex min-w-0 flex-1 items-center gap-2">
                  <input
                    type="checkbox"
                    checked={Boolean(selectedIds[entry.id])}
                    onChange={(e) => {
                      patch({
                        selectedIds: {
                          ...selectedIds,
                          [entry.id]: e.target.checked,
                        },
                      });
                    }}
                    aria-label={`Select ${entry.url}`}
                    className="accent-accent"
                  />

                  <MethodBadge method={entry.method} compact />

                  <span
                    className={`font-semibold ${statusToneClass(entry.statusCode)}`}
                  >
                    {entry.statusCode}
                  </span>

                  <span className="truncate text-ink">
                    {entry.url}
                  </span>
                </div>

                <div className="flex shrink-0 items-center gap-3 text-[11px] text-subtle">
                  <span>{entry.durationMs.toFixed(0)} ms</span>
                  <span>{(entry.sizeBytes / 1024).toFixed(1)} KB</span>

                  <button
                    type="button"
                    onClick={() => {
                      handleOpenEntry(entry);
                    }}
                    className="inline-flex items-center gap-1 rounded border border-line px-2 py-0.5 text-muted hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 focus-visible:outline-none"
                  >
                    <ExternalLink className="h-3 w-3" />
                    Inspect
                  </button>
                </div>
              </div>
            )}
          />
        )}
      </div>
    </div>
  );
}

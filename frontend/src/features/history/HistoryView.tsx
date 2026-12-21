import { useState } from 'react';
import { Trash2 } from 'lucide-react';

import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { normalizeHttpRequest } from '@/shared/lib/requestNormalize';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type { HttpRequest, HistoryEntry } from '@/shared/types/domain';

import { HistoryList } from './HistoryList';
import { HistoryFilterBar } from './HistoryFilterBar';
import {
  filterHistory,
  hasActiveFilters,
  NO_HISTORY_FILTERS,
  STARTER_COLLECTION_ID,
} from './historyFormat';

/**
 * Bounded request execution history viewer with search, pinning,
 * clear unpinned, and one-click replay into a workbench tab.
 */
export function HistoryView() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [filters, setFilters] = useState(NO_HISTORY_FILTERS);
  const [confirmClear, setConfirmClear] = useState(false);

  const filtered = filterHistory(snapshot?.history ?? [], filters);

  if (!snapshot) return null;

  const handleTogglePin = async (id: string) => {
    if (!transport) return;
    try {
      await transport.toggleHistoryPin(id);
      await refreshSnapshot();
    } catch (err) {
      showToast(
        err instanceof Error ? err.message : 'Failed to toggle pin',
        'error',
      );
    }
  };

  const handleClear = async () => {
    if (!transport) return;
    try {
      await transport.clearHistory();
      await refreshSnapshot();
      setConfirmClear(false);
      showToast('Cleared unpinned history', 'info');
    } catch (err) {
      showToast(
        err instanceof Error ? err.message : 'Failed to clear history',
        'error',
      );
    }
  };

  const handleReplay = async (entry: HistoryEntry) => {
    // List calls leave the (large) request snapshot out; fetch it for the one entry being replayed.
    let snapshotJson = entry.requestSnapshot;

    if (!snapshotJson && transport) {
      try {
        snapshotJson = (await transport.getHistoryEntry(entry.id))
          .requestSnapshot;
      } catch {
        // Falls through to the URL + method replay below.
      }
    }

    if (snapshotJson) {
      try {
        const restored = JSON.parse(snapshotJson) as Partial<HttpRequest>;
        openRequestTab(
          normalizeHttpRequest(
            {
              ...restored,
              id: `req-replay-${entry.id}`,
              updatedAt: new Date().toISOString(),
            },
            snapshot.settings,
          ),
        );

        return;
      } catch {
        // Fallback to URL + method replay if snapshot JSON is malformed
      }
    }

    openRequestTab(
      normalizeHttpRequest(
        {
          id: `req-replay-${entry.id}`,
          collectionId: snapshot.collections[0]?.id ?? STARTER_COLLECTION_ID,
          name: `${entry.method} ${entry.url}`,
          method: entry.method,
          url: entry.url,
          updatedAt: new Date().toISOString(),
        },
        snapshot.settings,
      ),
    );
  };

  return (
    <div className="flex h-full flex-col gap-5 bg-surface px-[26px] py-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
            Activity
          </span>
          <h1 className="mt-0.5 text-[26px] font-extrabold tracking-[-0.025em] text-ink">
            History
          </h1>
          <p className="mt-1 text-[13.5px] text-muted">
            Stored locally. Showing {snapshot.history.length} of max{' '}
            {snapshot.settings.maxHistory} retained entries (pinned entries are
            never evicted).
          </p>
        </div>
        <button
          type="button"
          onClick={() => {
            setConfirmClear(true);
          }}
          className="inline-flex h-[32px] items-center gap-1.5 rounded-[9px] border border-danger/45 px-3 text-[12px] font-bold text-danger transition-colors hover:bg-danger-soft"
        >
          <Trash2 className="h-3.5 w-3.5" />
          Clear history
        </button>
      </div>

      <div className="h-px shrink-0 bg-line" />

      <HistoryFilterBar
        filters={filters}
        onChange={setFilters}
        shown={filtered.length}
        total={snapshot.history.length}
        filtering={hasActiveFilters(filters)}
      />

      <HistoryList
        entries={filtered}
        onTogglePin={(id) => {
          void handleTogglePin(id);
        }}
        onReplay={(entry) => {
          void handleReplay(entry);
        }}
      />

      <ConfirmDialog
        open={confirmClear}
        title="Clear unpinned history?"
        description="This removes all unpinned execution history entries from local storage. Pinned entries will be kept."
        tone="danger"
        confirmLabel="Clear history"
        onConfirm={() => {
          void handleClear();
        }}
        onCancel={() => {
          setConfirmClear(false);
        }}
      />
    </div>
  );
}

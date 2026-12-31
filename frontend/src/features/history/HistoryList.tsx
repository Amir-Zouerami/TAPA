import { useRef } from 'react';
import { Pin, PinOff, RotateCcw } from 'lucide-react';
import { useVirtualizer } from '@tanstack/react-virtual';

import { ActionButton } from '@/shared/ui/Button';
import { EmptyState } from '@/shared/ui/EmptyState';
import { TappyMascot } from '@/shared/ui/TappyMascot';
import { MethodBadge } from '@/shared/ui/MethodBadge';
import type { HistoryEntry } from '@/shared/types/domain';

import { statusTone, formatRelativeTime } from './historyFormat';

interface HistoryListProps {
  entries: HistoryEntry[];
  onTogglePin: (id: string) => void;
  onReplay: (entry: HistoryEntry) => void;
}

const TONE_CLASS = {
  ok: 'text-ok-ink',
  error: 'text-danger-ink',
  neutral: 'text-muted',
} as const;

/**
 * Virtualized history rows. Kept as its own component because the virtualizer
 * opts out of React Compiler, and that should not extend to the whole view.
 */
export function HistoryList({
  entries,
  onTogglePin,
  onReplay,
}: HistoryListProps) {
  // TanStack Virtual returns unmemoizable functions; opt this leaf out only.
  'use no memo';

  const listRef = useRef<HTMLDivElement>(null);

  const rowVirtualizer = useVirtualizer({
    count: entries.length,
    getScrollElement: () => listRef.current,
    estimateSize: () => 40,
    overscan: 8,
  });

  return (
    <div
      ref={listRef}
      className="flex-1 overflow-y-auto rounded-lg border border-line bg-surface"
    >
      {entries.length === 0 ? (
        <EmptyState variant="centeredStack">
          <TappyMascot mood="sleeping" className="h-16 w-16 opacity-80" />
          No history entries match your filter.
        </EmptyState>
      ) : (
        <div
          style={{
            height: `${String(rowVirtualizer.getTotalSize())}px`,
            width: '100%',
            position: 'relative',
          }}
        >
          {rowVirtualizer.getVirtualItems().map((vRow) => {
            const entry = entries[vRow.index];

            if (!entry) return null;

            const shownUrl = entry.resolvedUrl || entry.url;

            return (
              <div
                key={entry.id}
                style={{
                  position: 'absolute',
                  top: 0,
                  left: 0,
                  width: '100%',
                  height: `${String(vRow.size)}px`,
                  transform: `translateY(${String(vRow.start)}px)`,
                }}
                className="flex items-center justify-between gap-3 border-b border-line/60 px-3 text-xs hover:bg-sunken/50"
              >
                <div className="flex min-w-0 flex-1 items-center gap-2.5">
                  <MethodBadge method={entry.method} compact />
                  <span
                    className={`font-mono font-semibold ${TONE_CLASS[statusTone(entry.statusCode)]}`}
                  >
                    {entry.statusCode === 0 ? 'ERR' : entry.statusCode}
                  </span>
                  <span
                    title={shownUrl}
                    className="truncate font-mono text-ink"
                  >
                    {shownUrl}
                  </span>
                </div>

                <div className="flex shrink-0 items-center gap-2 font-mono text-[11px] text-subtle">
                  <span title={entry.executedAt} className="hidden sm:inline">
                    {formatRelativeTime(entry.executedAt)}
                  </span>
                  <span className="hidden sm:inline">
                    {entry.durationMs.toFixed(0)} ms
                  </span>
                  <span className="hidden sm:inline">
                    {(entry.sizeBytes / 1024).toFixed(1)} KB
                  </span>

                  <ActionButton
                    onClick={() => {
                      onTogglePin(entry.id);
                    }}
                    aria-label={entry.pinned ? 'Unpin entry' : 'Pin entry'}
                    aria-pressed={entry.pinned}
                    className={`rounded p-1 hover:bg-sunken focus-visible:outline-2 focus-visible:outline-accent ${
                      entry.pinned ? 'text-warn-ink' : 'text-subtle'
                    }`}
                    title={entry.pinned ? 'Unpin' : 'Pin'}
                  >
                    {entry.pinned ? (
                      <PinOff className="h-3.5 w-3.5" />
                    ) : (
                      <Pin className="h-3.5 w-3.5" />
                    )}
                  </ActionButton>

                  <ActionButton
                    onClick={() => {
                      onReplay(entry);
                    }}
                    aria-label="Replay in new tab"
                    className="rounded p-1 text-muted hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:outline-accent"
                    title="Replay in New Tab"
                  >
                    <RotateCcw className="h-3.5 w-3.5" />
                  </ActionButton>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

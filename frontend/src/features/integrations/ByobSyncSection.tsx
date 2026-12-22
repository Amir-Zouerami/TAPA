import { useState } from 'react';
import { CloudUpload, CloudDownload } from 'lucide-react';

import type { SyncConflict } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';
import { OK_TEXT, WARN_TEXT, SECTION_CARD, PRIMARY_BUTTON } from './styles';

const OUTLINE_BUTTON =
  'rounded border border-line px-3 py-1.5 text-xs hover:bg-sunken disabled:cursor-not-allowed disabled:opacity-50';

function isSameConflict(a: SyncConflict, b: SyncConflict) {
  return a.entityType === b.entityType && a.entityId === b.entityId;
}

/**
 * BYOB sync controls plus conflict resolution. The conflict list is
 * recomputed after every pull so it never shows entries that were already
 * reconciled.
 */
export function ByobSyncSection() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [conflicts, setConflicts] = useState<SyncConflict[] | null>(null);
  const { run, pending } = useAsyncAction();

  if (!snapshot) return null;

  const checkConflicts = () => {
    if (!transport) return;

    void run('Conflict check failed', async () => {
      setConflicts(await transport.previewByobConflicts());
    });
  };

  const pull = () => {
    if (!transport) return;

    void run('BYOB pull failed', async () => {
      await transport.pullByobSync();
      await refreshSnapshot();

      if (conflicts) setConflicts(await transport.previewByobConflicts());

      showToast('Pulled BYOB sync bundle', 'success');
    });
  };

  const push = () => {
    if (!transport) return;

    void run('BYOB push failed', async () => {
      await transport.pushByobSync();
      showToast('Pushed BYOB sync bundle', 'success');
    });
  };

  const resolve = (conflict: SyncConflict, side: 'local' | 'remote') => {
    if (!transport) return;

    void run(
      side === 'local'
        ? 'Failed to resolve conflict'
        : 'Failed to apply remote change',
      async () => {
        await transport.resolveByobConflict(
          conflict.entityType,
          conflict.entityId,
          side,
        );

        if (side === 'remote') await refreshSnapshot();

        setConflicts((prev) =>
          prev ? prev.filter((item) => !isSameConflict(item, conflict)) : null,
        );
        showToast(
          side === 'local'
            ? `Kept local "${conflict.name}"`
            : `Applied remote "${conflict.name}"`,
          'success',
        );
      },
    );
  };

  return (
    <section
      className={`flex flex-col gap-3 ${SECTION_CARD}`}
      aria-busy={pending}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-semibold text-ink">
            BYOB (Bring Your Own Backend) Sync
          </h3>

          <p className="font-mono text-xs text-subtle">
            Endpoint:{' '}
            {snapshot.settings.byobSyncUrl ||
              'Not configured (set in Settings)'}
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            disabled={pending}
            onClick={checkConflicts}
            className={`${OUTLINE_BUTTON} ${WARN_TEXT}`}
          >
            Check Conflicts
          </button>

          <button
            type="button"
            disabled={pending}
            onClick={pull}
            className={`inline-flex items-center gap-1.5 text-muted ${OUTLINE_BUTTON}`}
          >
            <CloudDownload className="h-3.5 w-3.5" />
            Pull
          </button>

          <button
            type="button"
            disabled={pending}
            onClick={push}
            className={`inline-flex items-center gap-1.5 ${PRIMARY_BUTTON}`}
          >
            <CloudUpload className="h-3.5 w-3.5" />
            Push
          </button>
        </div>
      </div>

      {conflicts && (
        <div className="rounded border border-line bg-canvas p-3 text-xs">
          <div className="mb-2 flex items-center justify-between font-semibold text-ink">
            <span>Sync Conflicts ({conflicts.length})</span>

            <button
              type="button"
              onClick={() => {
                setConflicts(null);
              }}
              className="text-subtle hover:text-ink"
            >
              Close
            </button>
          </div>

          {conflicts.length === 0 ? (
            <div className="text-subtle">No conflicts detected.</div>
          ) : (
            <div className="flex flex-col gap-2">
              {conflicts.map((c) => (
                <div
                  key={`${c.entityType}-${c.entityId}`}
                  className="flex flex-wrap items-center justify-between gap-2 rounded border border-line bg-surface p-2.5"
                >
                  <div className="min-w-0">
                    <div className="font-semibold text-ink">
                      [{c.entityType}] {c.name}
                    </div>

                    <div className="font-mono text-[11px] text-subtle">
                      Local: {c.localSummary} · Remote: {c.remoteSummary}
                    </div>
                  </div>

                  <div className="flex items-center gap-1.5">
                    <button
                      type="button"
                      disabled={pending}
                      onClick={() => {
                        resolve(c, 'local');
                      }}
                      className={`${OUTLINE_BUTTON} px-2 py-1 text-[11px] ${OK_TEXT}`}
                    >
                      Keep Local
                    </button>

                    <button
                      type="button"
                      disabled={pending}
                      onClick={() => {
                        resolve(c, 'remote');
                      }}
                      className={`${OUTLINE_BUTTON} px-2 py-1 text-[11px] ${WARN_TEXT}`}
                    >
                      Take Remote
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </section>
  );
}

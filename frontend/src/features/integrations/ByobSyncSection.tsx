import { useState } from 'react';
import { CloudUpload, CloudDownload } from 'lucide-react';

import { SectionCard } from '@/shared/ui/SectionCard';
import { Button, ActionButton } from '@/shared/ui/Button';
import type { SyncConflict } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useAsyncAction } from './useAsyncAction';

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
    <SectionCard
      as="section"
      variant="padded"
      className="flex flex-col gap-3"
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
          <Button
            disabled={pending}
            onClick={checkConflicts}
            size="sm"
          >
            Check Conflicts
          </Button>

          <Button
            disabled={pending}
            leadingIcon={<CloudDownload className="h-3.5 w-3.5" />}
            onClick={pull}
            size="sm"
          >
            Pull
          </Button>

          <Button
            disabled={pending}
            leadingIcon={<CloudUpload className="h-3.5 w-3.5" />}
            onClick={push}
            size="sm"
            variant="primary"
          >
            Push
          </Button>
        </div>
      </div>

      {conflicts && (
        <div className="rounded border border-line bg-canvas p-3 text-xs">
          <div className="mb-2 flex items-center justify-between font-semibold text-ink">
            <span>Sync Conflicts ({conflicts.length})</span>

            <ActionButton
              onClick={() => {
                setConflicts(null);
              }}
              className="text-subtle hover:text-ink"
            >
              Close
            </ActionButton>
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
                    <Button
                      disabled={pending}
                      onClick={() => {
                        resolve(c, 'local');
                      }}
                      size="sm"
                    >
                      Keep Local
                    </Button>

                    <Button
                      disabled={pending}
                      onClick={() => {
                        resolve(c, 'remote');
                      }}
                      size="sm"
                    >
                      Take Remote
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </SectionCard>
  );
}

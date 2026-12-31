import { useState } from 'react';
import { Plus, ListTree, LayoutGrid } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { ActionButton } from '@/shared/ui/Button';
import { errorMessage } from '@/shared/lib/errors';
import type { Collection } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { EndpointMap } from './EndpointMap';
import { CollectionTree } from './CollectionTree';
import { RunReportDialog } from './RunReportDialog';
import { useCollectionsUi } from './useCollectionsUi';
import { matchesQuery, buildTreeIndex } from './treeIndex';
import { useCollectionActions } from './useCollectionActions';
import { CollectionSettingsDialog } from './CollectionSettingsDialog';

const HEADER_BUTTON =
  'rounded p-1 text-subtle hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:outline-accent';

/**
 * Collections & Folders explorer supporting both hierarchical tree view
 * and a visual Endpoint Map node graph, plus a built-in Collection Runner.
 */
export function CollectionsView() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const explorerMode = useWorkspaceStore((s) => s.explorerMode);
  const setExplorerMode = useWorkspaceStore((s) => s.setExplorerMode);
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const filter = useCollectionsUi((s) => s.filter);
  const setFilter = useCollectionsUi((s) => s.setFilter);

  const actions = useCollectionActions();
  const [editingColId, setEditingColId] = useState<string | null>(null);

  if (!snapshot) return null;

  const query = filter.trim().toLowerCase();
  const index = buildTreeIndex(snapshot.folders, snapshot.requests);
  const filteredRequests = snapshot.requests.filter((r) =>
    matchesQuery(r, query),
  );
  const editingCol = editingColId
    ? snapshot.collections.find((c) => c.id === editingColId)
    : undefined;

  const saveSettings = async (draft: Collection) => {
    if (!transport || !editingCol) return;

    try {
      // Patch only the fields the dialog edits onto the stored copy.
      await transport.saveCollection({
        ...editingCol,
        name: draft.name,
        syncMode: draft.syncMode,
        sharedAuth: draft.sharedAuth,
      });

      setEditingColId(null);
      await refreshSnapshot();
      showToast('Updated collection settings', 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to update collection'), 'error');
    }
  };

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between border-b border-line px-3 py-2">
        <span className="text-xs font-semibold tracking-wider text-subtle uppercase">
          Collections
        </span>

        <div className="flex items-center gap-1">
          <ActionButton
            onClick={() => {
              setExplorerMode(explorerMode === 'list' ? 'map' : 'list');
            }}
            className={HEADER_BUTTON}
            aria-label={
              explorerMode === 'list'
                ? 'Switch to endpoint map'
                : 'Switch to list view'
            }
            title={
              explorerMode === 'list'
                ? 'Switch to Endpoint Map'
                : 'Switch to List View'
            }
          >
            {explorerMode === 'list' ? (
              <LayoutGrid className="h-3.5 w-3.5" />
            ) : (
              <ListTree className="h-3.5 w-3.5" />
            )}
          </ActionButton>

          <ActionButton
            onClick={() => {
              void actions.createCollection();
            }}
            className={HEADER_BUTTON}
            aria-label="New collection"
            title="New Collection"
          >
            <Plus className="h-3.5 w-3.5" />
          </ActionButton>
        </div>
      </div>

      <div className="border-b border-line px-2.5 py-2">
        <Input
          variant="bare"
          type="text"
          value={filter}
          onChange={(e) => {
            setFilter(e.target.value);
          }}
          aria-label="Filter endpoints"
          placeholder="Filter endpoints..."
          className="w-full rounded-md border border-line bg-canvas px-2.5 py-1 text-xs text-ink outline-none focus:border-accent focus-visible:outline-2 focus-visible:outline-accent"
        />
      </div>

      <div className="flex-1 overflow-y-auto p-2">
        {explorerMode === 'map' ? (
          <EndpointMap
            collections={snapshot.collections}
            requests={filteredRequests}
            onOpen={openRequestTab}
          />
        ) : (
          <CollectionTree
            collections={snapshot.collections}
            index={index}
            query={query}
            actions={actions}
            onEditSettings={(col) => {
              setEditingColId(col.id);
            }}
          />
        )}
      </div>

      {editingCol && (
        <CollectionSettingsDialog
          key={editingCol.id}
          collection={editingCol}
          onSave={(draft) => {
            void saveSettings(draft);
          }}
          onClose={() => {
            setEditingColId(null);
          }}
        />
      )}

      {actions.runReport && (
        <RunReportDialog
          report={actions.runReport}
          onClose={actions.closeRunReport}
        />
      )}
    </div>
  );
}

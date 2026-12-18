import { useState } from 'react';
import {
  Play,
  Plus,
  Square,
  FolderPlus,
  ChevronDown,
  ChevronRight,
  SlidersHorizontal,
} from 'lucide-react';

import type { Collection } from '@/shared/types/domain';
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import type { TreeIndex } from './treeIndex';
import { FolderBranch } from './FolderBranch';
import { RowDeleteButton } from './RowDeleteButton';
import { useCollectionsUi } from './useCollectionsUi';
import { RunWithDataButton } from './RunWithDataButton';
import { RowDuplicateButton } from './RowDuplicateButton';
import type { CollectionActions } from './useCollectionActions';
import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';

interface CollectionTreeProps {
  collections: Collection[];
  index: TreeIndex;
  query: string;
  actions: CollectionActions;
  onEditSettings: (col: Collection) => void;
}

/** Collapsible list of collections, each hosting its folder/request tree. */
export function CollectionTree({
  collections,
  index,
  query,
  actions,
  onEditSettings,
}: CollectionTreeProps) {
  return (
    <div className="flex flex-col gap-1.5">
      {collections.map((col) => (
        <CollectionRow
          key={col.id}
          col={col}
          index={index}
          query={query}
          actions={actions}
          canDelete={collections.length > 1}
          onEditSettings={onEditSettings}
        />
      ))}
    </div>
  );
}

interface CollectionRowProps {
  col: Collection;
  index: TreeIndex;
  query: string;
  actions: CollectionActions;
  canDelete: boolean;
  onEditSettings: (col: Collection) => void;
}

function CollectionRow({
  col,
  index,
  query,
  actions,
  canDelete,
  onEditSettings,
}: CollectionRowProps) {
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);
  const expanded = useCollectionsUi((s) => s.expandedCols[col.id]);
  const stale = useCollectionsUi((s) => s.staleCols[col.id]);
  const dragging = useCollectionsUi((s) => s.draggingReqId);

  const isOpen = expanded ?? true;
  const running = actions.runningColId !== null;
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const activeEnvName = useWorkspaceStore(
    (s) => s.snapshot?.environments.find((e) => e.id === activeEnvId)?.name,
  );
  const allRequests = useWorkspaceStore((s) => s.snapshot?.requests ?? []);
  const [confirmRun, setConfirmRun] = useState(false);

  const reqCount = allRequests.filter((r) => r.collectionId === col.id).length;
  const isProd = Boolean(activeEnvName && /prod/i.test(activeEnvName));

  return (
    <div
      className="flex flex-col"
      onDragOver={(e) => {
        if (dragging) e.preventDefault();
      }}
      onDrop={(e) => {
        e.preventDefault();
        void actions.dropRequest(col.id, '');
      }}
    >
      <div className="group flex items-center gap-1 rounded px-1.5 py-1 hover:bg-sunken/60">
        <button
          type="button"
          aria-expanded={isOpen}
          onClick={() => {
            actions.toggleCollection(col, isOpen);
          }}
          className="flex min-w-0 flex-1 items-center gap-1.5 text-left text-xs font-semibold text-ink focus-visible:outline-2 focus-visible:outline-accent"
        >
          {isOpen ? (
            <ChevronDown className="h-3.5 w-3.5 shrink-0 text-subtle" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5 shrink-0 text-subtle" />
          )}
          <span className="truncate">{col.name}</span>

          {col.syncMode === 'readonly' && (
            <span className="rounded bg-warn-soft px-1 py-0.5 text-[9px] font-medium text-warn-ink">
              RO
            </span>
          )}

          {stale && (
            <span
              title="Schematica was unreachable; showing cached requests"
              className="rounded bg-warn-soft px-1 py-0.5 text-[9px] font-medium text-warn-ink"
            >
              stale
            </span>
          )}
        </button>

        <button
          type="button"
          onClick={() => {
            onEditSettings(col);
          }}
          className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
          aria-label="Collection shared headers and variables"
          title="Collection Shared Headers & Variables"
        >
          <SlidersHorizontal className="h-3 w-3" />
        </button>

        {actions.runningColId === col.id ? (
          <button
            type="button"
            onClick={actions.stopRun}
            className={`${ROW_ACTION_BUTTON} text-danger-ink hover:bg-danger-soft`}
            aria-label="Stop run"
            title="Stop Run"
          >
            <Square className="h-3 w-3" />
          </button>
        ) : (
          <>
            <button
              type="button"
              onClick={() => {
                if (reqCount === 0) {
                  useWorkspaceStore
                    .getState()
                    .showToast('This collection has no requests to run.', 'info');
                  return;
                }
                setConfirmRun(true);
              }}
              disabled={running}
              className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL} text-ok-ink hover:bg-ok-soft disabled:cursor-not-allowed disabled:opacity-40`}
              aria-label="Run collection"
              title="Run Collection"
            >
              <Play className="h-3 w-3" />
            </button>

            <RunWithDataButton
              disabled={running}
              onRun={(data) => {
                void actions.runCollection(col.id, data);
              }}
            />
          </>
        )}

        <button
          type="button"
          onClick={() => {
            void actions.createFolder(col.id);
          }}
          className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
          aria-label="Add folder"
          title="Add Folder"
        >
          <FolderPlus className="h-3 w-3" />
        </button>

        <button
          type="button"
          onClick={() => {
            createBlankTab(col.id);
          }}
          className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
          aria-label="Add request"
          title="Add Request"
        >
          <Plus className="h-3 w-3" />
        </button>

        <RowDuplicateButton
          noun="collection"
          onDuplicate={() => {
            void actions.duplicateCollection(col);
          }}
        />

        {canDelete && (
          <RowDeleteButton
            noun="collection"
            confirming={actions.confirmDeleteId === col.id}
            onDelete={() => {
              void actions.deleteCollection(col);
            }}
            onBlur={() => {
              actions.clearConfirm(col.id);
            }}
          />
        )}
      </div>

      {isOpen && (
        <FolderBranch
          index={index}
          colId={col.id}
          parentId=""
          query={query}
          actions={actions}
        />
      )}

      <ConfirmDialog
        open={confirmRun}
        title={`Run "${col.name}"?`}
        description={`This will execute ${String(reqCount)} request${reqCount === 1 ? '' : 's'} using ${activeEnvName ? `"${activeEnvName}"` : 'no active environment'}.`}
        detail={
          isProd && activeEnvName
            ? `Warning: "${activeEnvName}" looks like a Production environment. Real data may be modified.`
            : undefined
        }
        tone={isProd ? 'danger' : 'warn'}
        confirmLabel={`Run ${String(reqCount)} request${reqCount === 1 ? '' : 's'}`}
        onConfirm={() => {
          setConfirmRun(false);
          void actions.runCollection(col.id);
        }}
        onCancel={() => {
          setConfirmRun(false);
        }}
      />
    </div>
  );
}

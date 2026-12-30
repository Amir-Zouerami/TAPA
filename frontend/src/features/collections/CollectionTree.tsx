import { useState } from 'react';
import {
  Copy,
  Play,
  Plus,
  Table2,
  Square,
  Trash2,
  Pencil,
  Settings2,
  FolderPlus,
  ChevronDown,
  ChevronRight,
  SlidersHorizontal,
} from 'lucide-react';

import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { RowMenu, type RowMenuItem } from '@/shared/ui/RowMenu';
import type { Collection, HttpRequest } from '@/shared/types/domain';
import { useVariablesTarget } from '@/shared/stores/variablesTarget';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { RowActions } from './RowActions';
import type { TreeIndex } from './treeIndex';
import { FolderBranch } from './FolderBranch';
import { InlineRename } from './InlineRename';
import { useRunDataFile } from './RunWithDataButton';
import { useCollectionsUi } from './useCollectionsUi';
import type { CollectionActions } from './useCollectionActions';

/** One shared empty list, so the selector above returns a stable value before the workspace loads. */
const NO_REQUESTS: HttpRequest[] = [];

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
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const expanded = useCollectionsUi((s) => s.expandedCols[col.id]);
  const stale = useCollectionsUi((s) => s.staleCols[col.id]);
  const dragging = useCollectionsUi((s) => s.draggingReqId);

  const isOpen = expanded ?? true;
  const running = actions.runningColId !== null;
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const activeEnvName = useWorkspaceStore(
    (s) => s.snapshot?.environments.find((e) => e.id === activeEnvId)?.name,
  );
  const allRequests = useWorkspaceStore(
    (s) => s.snapshot?.requests ?? NO_REQUESTS,
  );
  const [confirmRun, setConfirmRun] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [renaming, setRenaming] = useState(false);
  const { input: dataInput, open: pickDataFile } = useRunDataFile((data) => {
    void actions.runCollection(col.id, data);
  });

  const reqCount = allRequests.filter((r) => r.collectionId === col.id).length;
  const isProd = Boolean(activeEnvName && /prod/i.test(activeEnvName));

  const menuItems: RowMenuItem[] = [
    {
      label: 'Rename',
      icon: <Pencil className="h-3.5 w-3.5" />,
      onSelect: () => {
        setRenaming(true);
      },
    },
    {
      label: 'Variables & shared headers…',
      icon: <SlidersHorizontal className="h-3.5 w-3.5" />,
      onSelect: () => {
        useVariablesTarget
          .getState()
          .request({ kind: 'collection', id: col.id });
        setSidebarSection('environments');
      },
    },
    {
      label: 'Collection settings…',
      icon: <Settings2 className="h-3.5 w-3.5" />,
      onSelect: () => {
        onEditSettings(col);
      },
    },
    {
      label: 'Add folder',
      icon: <FolderPlus className="h-3.5 w-3.5" />,
      separated: true,
      onSelect: () => {
        void actions.createFolder(col.id);
      },
    },
    {
      label: 'Add request',
      icon: <Plus className="h-3.5 w-3.5" />,
      onSelect: () => {
        createBlankTab(col.id);
      },
    },
    {
      label: 'Run collection',
      icon: <Play className="h-3.5 w-3.5" />,
      separated: true,
      disabled: running,
      onSelect: () => {
        if (reqCount === 0) {
          useWorkspaceStore
            .getState()
            .showToast('This collection has no requests to run.', 'info');
          return;
        }
        setConfirmRun(true);
      },
    },
    {
      label: 'Run with data file…',
      icon: <Table2 className="h-3.5 w-3.5" />,
      disabled: running,
      onSelect: pickDataFile,
    },
    {
      label: 'Duplicate',
      icon: <Copy className="h-3.5 w-3.5" />,
      separated: true,
      onSelect: () => {
        void actions.duplicateCollection(col);
      },
    },
    ...(canDelete
      ? [
          {
            label: 'Delete',
            icon: <Trash2 className="h-3.5 w-3.5" />,
            danger: true,
            onSelect: () => {
              setConfirmDelete(true);
            },
          },
        ]
      : []),
  ];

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
      <div className="group relative flex items-center gap-1 rounded px-1.5 py-1 hover:bg-sunken/60">
        {renaming ? (
          <div className="flex min-w-0 flex-1 items-center gap-1.5">
            <ChevronDown className="h-3.5 w-3.5 shrink-0 text-subtle" />
            <InlineRename
              initial={col.name}
              ariaLabel="Collection name"
              onCommit={(name) => {
                setRenaming(false);
                void actions.renameCollection(col, name);
              }}
              onCancel={() => {
                setRenaming(false);
              }}
            />
          </div>
        ) : (
          <button
            type="button"
            aria-expanded={isOpen}
            title={col.name}
            onClick={() => {
              actions.toggleCollection(col, isOpen);
            }}
            onDoubleClick={() => {
              setRenaming(true);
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
        )}

        <RowActions>
          {actions.runningColId === col.id && (
            <button
              type="button"
              onClick={actions.stopRun}
              className="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-danger-ink hover:bg-danger-soft"
              aria-label="Stop run"
              title="Stop Run"
            >
              <Square className="h-3 w-3" />
            </button>
          )}

          <button
            type="button"
            onClick={() => {
              createBlankTab(col.id);
            }}
            className="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-subtle hover:bg-line hover:text-ink focus-visible:outline-2 focus-visible:outline-accent"
            aria-label="Add request"
            title="Add Request"
          >
            <Plus className="h-3 w-3" />
          </button>

          <RowMenu
            label={`Actions for ${col.name}`}
            items={menuItems}
            alwaysVisible
          />
        </RowActions>
        {dataInput}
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
        open={confirmDelete}
        title={`Delete "${col.name}"?`}
        description="This deletes the collection with its folders and requests. Open tabs for them close, and unsaved edits in those tabs are lost."
        tone="danger"
        confirmLabel="Delete collection"
        onConfirm={() => {
          setConfirmDelete(false);
          void actions.deleteCollection(col);
        }}
        onCancel={() => {
          setConfirmDelete(false);
        }}
      />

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

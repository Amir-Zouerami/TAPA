import { useState } from 'react';
import {
  Copy,
  Plus,
  Pencil,
  Trash2,
  ChevronDown,
  ChevronRight,
  Folder as FolderIcon,
} from 'lucide-react';

import { TreeRow } from '@/shared/ui/TreeRow';
import { ActionButton } from '@/shared/ui/Button';
import { MethodBadge } from '@/shared/ui/MethodBadge';
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { RowMenu, type RowMenuItem } from '@/shared/ui/RowMenu';
import type { Folder, HttpRequest } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { RowActions } from './RowActions';
import { InlineRename } from './InlineRename';
import { useCollectionsUi } from './useCollectionsUi';
import type { CollectionActions } from './useCollectionActions';
import { getChildren, matchesQuery, type TreeIndex } from './treeIndex';

interface FolderBranchProps {
  index: TreeIndex;
  colId: string;
  parentId: string;
  query: string;
  actions: CollectionActions;
}

/**
 * Children of one parent (collection root or folder): sub-folders first, then
 * requests. Recurses into expanded folders only.
 */
export function FolderBranch({
  index,
  colId,
  parentId,
  query,
  actions,
}: FolderBranchProps) {
  const children = getChildren(index, colId, parentId);
  const requests = children.requests.filter((r) => matchesQuery(r, query));

  return (
    <div className="ml-2 flex flex-col gap-0.5 border-l border-line/60 pl-2">
      {children.folders.map((folder) => (
        <FolderNode
          key={folder.id}
          folder={folder}
          index={index}
          colId={colId}
          query={query}
          actions={actions}
        />
      ))}

      {requests.map((req) => (
        <RequestRow key={req.id} req={req} actions={actions} />
      ))}
    </div>
  );
}

interface FolderNodeProps {
  folder: Folder;
  index: TreeIndex;
  colId: string;
  query: string;
  actions: CollectionActions;
}

function FolderNode({ folder, index, colId, query, actions }: FolderNodeProps) {
  const createBlankTab = useWorkspaceStore((s) => s.createBlankTab);
  const expanded = useCollectionsUi((s) => s.expandedFolders[folder.id]);
  const setFolderExpanded = useCollectionsUi((s) => s.setFolderExpanded);
  const dragging = useCollectionsUi((s) => s.draggingReqId);

  const [renaming, setRenaming] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const isOpen = expanded ?? Boolean(query);

  const menuItems: RowMenuItem[] = [
    {
      label: 'Rename',
      icon: <Pencil className="h-3.5 w-3.5" />,
      onSelect: () => {
        setRenaming(true);
      },
    },
    {
      label: 'New request in folder',
      icon: <Plus className="h-3.5 w-3.5" />,
      onSelect: () => {
        createBlankTab(colId, folder.id);
      },
    },
    {
      label: 'Duplicate',
      icon: <Copy className="h-3.5 w-3.5" />,
      separated: true,
      onSelect: () => {
        void actions.duplicateFolder(folder);
      },
    },
    {
      label: 'Delete',
      icon: <Trash2 className="h-3.5 w-3.5" />,
      danger: true,
      onSelect: () => {
        setConfirmDelete(true);
      },
    },
  ];

  return (
    <div
      onDragOver={(e) => {
        if (dragging) e.preventDefault();
      }}
      onDrop={(e) => {
        e.preventDefault();
        e.stopPropagation();
        void actions.dropRequest(colId, folder.id);
      }}
    >
      <div className="group relative flex items-center gap-1 rounded px-1.5 py-1 text-xs hover:bg-sunken/60">
        {renaming ? (
          <div className="flex min-w-0 flex-1 items-center gap-1.5">
            <FolderIcon className="h-3.5 w-3.5 shrink-0 text-warn-ink" />
            <InlineRename
              initial={folder.name}
              ariaLabel="Folder name"
              onCommit={(name) => {
                setRenaming(false);
                void actions.renameFolder(folder, name);
              }}
              onCancel={() => {
                setRenaming(false);
              }}
            />
          </div>
        ) : (
          <TreeRow
            aria-expanded={isOpen}
            title={folder.name}
            onClick={() => {
              setFolderExpanded(folder.id, !isOpen);
            }}
            onDoubleClick={() => {
              setRenaming(true);
            }}
            className="flex min-w-0 flex-1 items-center gap-1.5 text-left text-muted focus-visible:outline-2 focus-visible:outline-accent"
          >
            {isOpen ? (
              <ChevronDown className="h-3.5 w-3.5 shrink-0" />
            ) : (
              <ChevronRight className="h-3.5 w-3.5 shrink-0" />
            )}
            <FolderIcon className="h-3.5 w-3.5 shrink-0 text-warn-ink" />
            <span className="truncate font-medium">{folder.name}</span>
          </TreeRow>
        )}

        <RowActions>
          <ActionButton
            onClick={() => {
              createBlankTab(colId, folder.id);
            }}
            className="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-subtle hover:bg-line hover:text-ink focus-visible:outline-2 focus-visible:outline-accent"
            aria-label="New request in folder"
            title="New Request in Folder"
          >
            <Plus className="h-3 w-3" />
          </ActionButton>
          <RowMenu
            label={`Actions for folder ${folder.name}`}
            items={menuItems}
            alwaysVisible
          />
        </RowActions>
      </div>

      {isOpen && (
        <FolderBranch
          index={index}
          colId={colId}
          parentId={folder.id}
          query={query}
          actions={actions}
        />
      )}

      <ConfirmDialog
        open={confirmDelete}
        title={`Delete folder "${folder.name}"?`}
        description="This deletes the folder with everything inside it. Open tabs for those requests close, and unsaved edits in them are lost."
        tone="danger"
        confirmLabel="Delete folder"
        onConfirm={() => {
          setConfirmDelete(false);
          void actions.deleteFolder(folder);
        }}
        onCancel={() => {
          setConfirmDelete(false);
        }}
      />
    </div>
  );
}

interface RequestRowProps {
  req: HttpRequest;
  actions: CollectionActions;
}

function RequestRow({ req, actions }: RequestRowProps) {
  const openRequestTab = useWorkspaceStore((s) => s.openRequestTab);
  const setDragging = useCollectionsUi((s) => s.setDragging);
  const [renaming, setRenaming] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const menuItems: RowMenuItem[] = [
    {
      label: 'Rename',
      icon: <Pencil className="h-3.5 w-3.5" />,
      onSelect: () => {
        setRenaming(true);
      },
    },
    {
      label: 'Duplicate',
      icon: <Copy className="h-3.5 w-3.5" />,
      onSelect: () => {
        void actions.duplicateRequest(req);
      },
    },
    {
      label: 'Delete',
      icon: <Trash2 className="h-3.5 w-3.5" />,
      danger: true,
      separated: true,
      onSelect: () => {
        setConfirmDelete(true);
      },
    },
  ];

  return (
    <div
      draggable={!renaming}
      onDragStart={(e) => {
        e.dataTransfer.setData('text/plain', req.id);
        e.dataTransfer.effectAllowed = 'move';
        setDragging(req.id);
      }}
      onDragEnd={() => {
        setDragging(null);
      }}
      className="group relative flex items-center gap-1.5 rounded px-1.5 py-1 text-xs hover:bg-sunken/70"
    >
      {renaming ? (
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <MethodBadge method={req.method} compact />
          <InlineRename
            initial={req.name}
            ariaLabel="Request name"
            onCommit={(name) => {
              setRenaming(false);
              void actions.renameRequest(req, name);
            }}
            onCancel={() => {
              setRenaming(false);
            }}
          />
        </div>
      ) : (
        <TreeRow
          title={req.name}
          onClick={() => {
            openRequestTab(req);
          }}
          onDoubleClick={() => {
            setRenaming(true);
          }}
          className="flex min-w-0 flex-1 items-center gap-2 text-left focus-visible:outline-2 focus-visible:outline-accent"
        >
          <MethodBadge method={req.method} compact />
          <span className="truncate text-ink">{req.name}</span>
        </TreeRow>
      )}

      <RowActions>
        <RowMenu
          label={`Actions for request ${req.name}`}
          items={menuItems}
          alwaysVisible
        />
      </RowActions>

      <ConfirmDialog
        open={confirmDelete}
        title={`Delete "${req.name}"?`}
        description="This deletes the request. If it is open in a tab, the tab closes and unsaved edits are lost."
        tone="danger"
        confirmLabel="Delete request"
        onConfirm={() => {
          setConfirmDelete(false);
          void actions.deleteRequest(req);
        }}
        onCancel={() => {
          setConfirmDelete(false);
        }}
      />
    </div>
  );
}

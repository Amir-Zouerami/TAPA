import { useRef, useState } from 'react';
import {
  Plus,
  Pencil,
  ChevronDown,
  ChevronRight,
  Folder as FolderIcon,
} from 'lucide-react';

import { MethodBadge } from '@/shared/ui/MethodBadge';
import type { Folder, HttpRequest } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { RowDeleteButton } from './RowDeleteButton';
import { useCollectionsUi } from './useCollectionsUi';
import { RowDuplicateButton } from './RowDuplicateButton';
import type { CollectionActions } from './useCollectionActions';
import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';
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
  const [draftName, setDraftName] = useState(folder.name);
  const cancelledRef = useRef(false);

  const isOpen = expanded ?? Boolean(query);

  const finishRename = (save: boolean) => {
    // Escape unmounts the input, which can fire blur; the ref keeps that blur
    // from saving a rename the user just cancelled.
    if (!renaming) return;

    setRenaming(false);

    if (save && !cancelledRef.current) {
      void actions.renameFolder(folder, draftName);
    }
  };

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
      <div className="group flex items-center gap-1 rounded px-1.5 py-1 text-xs hover:bg-sunken/60">
        {renaming ? (
          <div className="flex min-w-0 flex-1 items-center gap-1.5">
            <FolderIcon className="h-3.5 w-3.5 shrink-0 text-warn-ink" />
            <input
              autoFocus
              type="text"
              aria-label="Folder name"
              value={draftName}
              onChange={(e) => {
                setDraftName(e.target.value);
              }}
              onBlur={() => {
                finishRename(true);
              }}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  finishRename(true);
                } else if (e.key === 'Escape') {
                  cancelledRef.current = true;
                  finishRename(false);
                }
              }}
              className="w-full rounded border border-accent bg-canvas px-1 py-0.5 text-xs text-ink outline-none"
            />
          </div>
        ) : (
          <button
            type="button"
            aria-expanded={isOpen}
            onClick={() => {
              setFolderExpanded(folder.id, !isOpen);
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
          </button>
        )}

        <button
          type="button"
          onClick={() => {
            cancelledRef.current = false;
            setDraftName(folder.name);
            setRenaming(true);
          }}
          className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
          aria-label="Rename folder"
          title="Rename Folder"
        >
          <Pencil className="h-3 w-3" />
        </button>

        <button
          type="button"
          onClick={() => {
            createBlankTab(colId, folder.id);
          }}
          className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
          aria-label="New request in folder"
          title="New Request in Folder"
        >
          <Plus className="h-3 w-3" />
        </button>

        <RowDuplicateButton
          noun="folder"
          onDuplicate={() => {
            void actions.duplicateFolder(folder);
          }}
        />

        <RowDeleteButton
          noun="folder"
          confirming={actions.confirmDeleteId === folder.id}
          onDelete={() => {
            void actions.deleteFolder(folder);
          }}
          onBlur={() => {
            actions.clearConfirm(folder.id);
          }}
        />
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

  return (
    <div
      draggable
      onDragStart={(e) => {
        e.dataTransfer.setData('text/plain', req.id);
        e.dataTransfer.effectAllowed = 'move';
        setDragging(req.id);
      }}
      onDragEnd={() => {
        setDragging(null);
      }}
      className="group flex items-center gap-1.5 rounded px-1.5 py-1 text-xs hover:bg-sunken/70"
    >
      <button
        type="button"
        onClick={() => {
          openRequestTab(req);
        }}
        className="flex min-w-0 flex-1 items-center gap-2 text-left focus-visible:outline-2 focus-visible:outline-accent"
      >
        <MethodBadge method={req.method} compact />
        <span className="truncate text-ink">{req.name}</span>
      </button>

      <RowDuplicateButton
        noun="request"
        onDuplicate={() => {
          void actions.duplicateRequest(req);
        }}
      />

      <RowDeleteButton
        noun="request"
        confirming={actions.confirmDeleteId === req.id}
        onDelete={() => {
          void actions.deleteRequest(req);
        }}
        onBlur={() => {
          actions.clearConfirm(req.id);
        }}
      />
    </div>
  );
}

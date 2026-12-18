import { useRef, useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type {
  Folder,
  Collection,
  HttpRequest,
  CollectionRunReport,
} from '@/shared/types/domain';

import { SAFE_METHODS } from './constants';
import { useCollectionsUi } from './useCollectionsUi';
import { nextCollectionName, collectFolderSubtreeIds } from './treeIndex';

/** Count of open tabs with unsaved edits among the given request ids. */
function countDirtyTabs(match: (req: HttpRequest) => boolean): number {
  return useWorkspaceStore
    .getState()
    .tabs.filter((t) => t.dirty && match(t.request)).length;
}

/**
 * Mutations behind the collections explorer: create, delete (two-click
 * confirm), rename, move, auto-sync and run. Deletes hit the backend first and
 * only then close tabs, so a failed delete never discards unsaved edits.
 */
export function useCollectionActions() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const closeTabIfPresent = useWorkspaceStore((s) => s.closeTabIfPresent);
  const detachDeletedFolderFromTabs = useWorkspaceStore(
    (s) => s.detachDeletedFolderFromTabs,
  );
  const updateTabRequest = useWorkspaceStore((s) => s.updateTabRequest);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const setColExpanded = useCollectionsUi((s) => s.setColExpanded);
  const setFolderExpanded = useCollectionsUi((s) => s.setFolderExpanded);
  const setDragging = useCollectionsUi((s) => s.setDragging);
  const markAutoSynced = useCollectionsUi((s) => s.markAutoSynced);
  const setColStale = useCollectionsUi((s) => s.setColStale);

  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [runningColId, setRunningColId] = useState<string | null>(null);
  const [runReport, setRunReport] = useState<CollectionRunReport | null>(null);
  const syncingRef = useRef(new Set<string>());
  const runIdRef = useRef<string | null>(null);

  /** Returns true once the user has confirmed (second click). */
  const confirmOnSecondClick = (id: string, dirtyWarning: string | null) => {
    if (confirmDeleteId === id) {
      setConfirmDeleteId(null);

      return true;
    }

    setConfirmDeleteId(id);

    if (dirtyWarning) showToast(dirtyWarning, 'info');

    return false;
  };

  const createCollection = async () => {
    if (!transport || !snapshot) return;

    try {
      const created = await transport.saveCollection({
        id: '',
        name: nextCollectionName(snapshot.collections.map((c) => c.name)),
        sharedAuth: { type: 'none' },
        sharedHeaders: [],
        variables: [],
        position: snapshot.collections.length,
        updatedAt: new Date().toISOString(),
      });

      setColExpanded(created.id, true);
      await refreshSnapshot();
      showToast(`Created collection "${created.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to create collection'), 'error');
    }
  };

  const createFolder = async (colId: string) => {
    if (!transport || !snapshot) return;

    try {
      const siblings = snapshot.folders.filter(
        (f) => f.collectionId === colId,
      ).length;
      const created = await transport.saveFolder({
        id: '',
        collectionId: colId,
        name: 'New Folder',
        sharedAuth: { type: 'inherit' },
        sharedHeaders: [],
        position: siblings,
        updatedAt: new Date().toISOString(),
      });

      setColExpanded(colId, true);
      setFolderExpanded(created.id, true);
      await refreshSnapshot();
    } catch (err) {
      showToast(errorMessage(err, 'Failed to create folder'), 'error');
    }
  };

  const duplicateCollection = async (col: Collection) => {
    if (!transport) return;

    try {
      const copy = await transport.duplicateCollection(col.id);

      setColExpanded(copy.id, true);
      await refreshSnapshot();
      showToast(`Created "${copy.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to duplicate collection'), 'error');
    }
  };

  /** Read-only (synced) collections take no new entries; duplicating the whole collection is the way to fork one. */
  const isReadOnly = (colId: string) =>
    snapshot?.collections.find((c) => c.id === colId)?.syncMode === 'readonly';

  const READ_ONLY_DUPLICATE =
    'This collection is read-only. Duplicate the whole collection to get an editable copy.';

  const duplicateFolder = async (folder: Folder) => {
    if (!transport) return;

    if (isReadOnly(folder.collectionId)) {
      showToast(READ_ONLY_DUPLICATE, 'error');

      return;
    }

    try {
      const copy = await transport.duplicateFolder(folder.id);

      setFolderExpanded(copy.id, true);
      await refreshSnapshot();
      showToast(`Created "${copy.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to duplicate folder'), 'error');
    }
  };

  const duplicateRequest = async (req: HttpRequest) => {
    if (!transport) return;

    if (isReadOnly(req.collectionId)) {
      showToast(READ_ONLY_DUPLICATE, 'error');

      return;
    }

    try {
      // A tab with unsaved edits is not what is stored; the copy is of the saved request.
      const copy = await transport.duplicateRequest(req.id);

      await refreshSnapshot();
      showToast(`Created "${copy.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to duplicate request'), 'error');
    }
  };

  const deleteCollection = async (col: Collection) => {
    if (!transport) return;

    const dirty = countDirtyTabs((r) => r.collectionId === col.id);
    const warning =
      dirty > 0
        ? `${String(dirty)} open tab(s) with unsaved changes will be discarded. Click delete again to confirm.`
        : null;

    if (!confirmOnSecondClick(col.id, warning)) return;

    try {
      await transport.deleteCollection(col.id);

      for (const tab of useWorkspaceStore.getState().tabs) {
        if (tab.request.collectionId === col.id) closeTabIfPresent(tab.id);
      }

      await refreshSnapshot();
      showToast(`Deleted "${col.name}"`, 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete collection'), 'error');
    }
  };

  const deleteRequest = async (req: HttpRequest) => {
    if (!transport) return;

    const dirty = countDirtyTabs((r) => r.id === req.id);
    const warning =
      dirty > 0
        ? 'This request has unsaved changes that will be discarded. Click delete again to confirm.'
        : null;

    if (!confirmOnSecondClick(req.id, warning)) return;

    try {
      await transport.deleteRequest(req.id);
      closeTabIfPresent(req.id);
      await refreshSnapshot();
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete request'), 'error');
    }
  };

  const deleteFolder = async (folder: Folder) => {
    if (!transport || !snapshot) return;

    if (!confirmOnSecondClick(folder.id, null)) return;

    // Nested folders go with it, so open tabs must drop every stale folderId.
    const removedIds = collectFolderSubtreeIds(snapshot.folders, folder.id);

    try {
      await transport.deleteFolder(folder.id);
      detachDeletedFolderFromTabs(folder.id, removedIds);
      await refreshSnapshot();
      showToast(`Deleted folder "${folder.name}"`, 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete folder'), 'error');
    }
  };

  const renameFolder = async (folder: Folder, name: string) => {
    const nextName = name.trim();

    if (!transport || !nextName || nextName === folder.name) return;

    try {
      await transport.saveFolder({ ...folder, name: nextName });
      await refreshSnapshot();
    } catch (err) {
      showToast(errorMessage(err, 'Failed to rename folder'), 'error');
    }
  };

  const dropRequest = async (targetColId: string, targetFolderId: string) => {
    const draggingReqId = useCollectionsUi.getState().draggingReqId;

    if (!transport || !snapshot || !draggingReqId) return;

    const req = snapshot.requests.find((r) => r.id === draggingReqId);

    setDragging(null);

    if (
      !req ||
      (req.collectionId === targetColId &&
        (req.folderId ?? '') === targetFolderId)
    ) {
      return;
    }

    const sourceCol = snapshot.collections.find(
      (c) => c.id === req.collectionId,
    );
    const targetCol = snapshot.collections.find((c) => c.id === targetColId);

    if (
      sourceCol?.syncMode === 'readonly' ||
      targetCol?.syncMode === 'readonly'
    ) {
      showToast(
        'Cannot move requests into or out of a Read-Only collection',
        'error',
      );

      return;
    }

    try {
      await transport.saveRequest({
        ...req,
        collectionId: targetColId,
        folderId: targetFolderId,
      });

      // A dirty tab keeps its own copy of the request; point it at the new
      // location so a later Save does not move the request back.
      updateTabRequest(
        req.id,
        (prev) => ({
          ...prev,
          collectionId: targetColId,
          folderId: targetFolderId,
        }),
        false,
      );

      await refreshSnapshot();
      showToast(`Moved "${req.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to move request'), 'error');
    }
  };

  const syncFromSchematica = (col: Collection) => {
    const { schematicaInstanceId, schematicaProjectId } = col;

    if (
      !transport ||
      !schematicaInstanceId ||
      !schematicaProjectId ||
      syncingRef.current.has(col.id)
    ) {
      return;
    }

    syncingRef.current.add(col.id);

    void transport
      .pullSchematicaProject(schematicaInstanceId, schematicaProjectId)
      .then(() => refreshSnapshot())
      .then(() => {
        markAutoSynced(col.id);
        setColStale(col.id, false);
        showToast(`Auto-synced "${col.name}" from Schematica`, 'info');
      })
      .catch(() => {
        // Offline instances keep cached requests usable; the badge tells the
        // user the data may be stale and the next open retries.
        setColStale(col.id, true);
      })
      .finally(() => {
        syncingRef.current.delete(col.id);
      });
  };

  const toggleCollection = (col: Collection, isOpen: boolean) => {
    const nextOpen = !isOpen;

    setColExpanded(col.id, nextOpen);

    const alreadySynced = useCollectionsUi.getState().autoSyncedCols[col.id];

    if (nextOpen && col.syncMode === 'auto' && !alreadySynced) {
      syncFromSchematica(col);
    }
  };

  /** Stops the run in progress; the report so far is still shown. */
  const stopRun = () => {
    const runId = runIdRef.current;

    if (transport && runId) void transport.cancelExecution(runId);
  };

  /** Runs a collection, over the rows of `data` (CSV/JSON text) when given. */
  const runCollection = async (colId: string, data?: string) => {
    if (!transport || !snapshot || runningColId) return;

    const unsafe = snapshot.requests.filter(
      (r) => r.collectionId === colId && !SAFE_METHODS.includes(r.method),
    );

    if (
      unsafe.length > 0 &&
      !window.confirm(
        `This collection contains ${String(unsafe.length)} request(s) that can change data (POST, PUT, PATCH, DELETE). Run it anyway?`,
      )
    ) {
      return;
    }

    const runId = `run-${String(Date.now())}`;

    runIdRef.current = runId;
    setRunningColId(colId);

    try {
      setRunReport(
        await transport.runCollection(colId, activeEnvId, runId, data),
      );
    } catch (err) {
      showToast(errorMessage(err, 'Collection run failed'), 'error');
    } finally {
      runIdRef.current = null;
      setRunningColId(null);
    }
  };

  return {
    confirmDeleteId,
    clearConfirm: (id: string) => {
      if (confirmDeleteId === id) setConfirmDeleteId(null);
    },
    runningColId,
    runReport,
    closeRunReport: () => {
      setRunReport(null);
    },
    createCollection,
    createFolder,
    duplicateCollection,
    duplicateFolder,
    duplicateRequest,
    deleteCollection,
    deleteRequest,
    deleteFolder,
    renameFolder,
    dropRequest,
    toggleCollection,
    runCollection,
    stopRun,
  };
}

export type CollectionActions = ReturnType<typeof useCollectionActions>;

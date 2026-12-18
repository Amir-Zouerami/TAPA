import type { Folder, HttpRequest } from '@/shared/types/domain';

/** Direct children (sub-folders and requests) of one parent in a collection. */
export interface TreeNode {
  folders: Folder[];
  requests: HttpRequest[];
}

/** collectionId -> parentFolderId ('' for the collection root) -> children. */
export type TreeIndex = Map<string, Map<string, TreeNode>>;

const EMPTY_NODE: TreeNode = { folders: [], requests: [] };

function nodeFor(index: TreeIndex, colId: string, parentId: string): TreeNode {
  let byParent = index.get(colId);

  if (!byParent) {
    byParent = new Map();
    index.set(colId, byParent);
  }

  let node = byParent.get(parentId);

  if (!node) {
    node = { folders: [], requests: [] };
    byParent.set(parentId, node);
  }

  return node;
}

/**
 * Buckets folders and requests by collection and parent in a single pass so
 * rendering a tree does not re-filter the whole workspace for every folder.
 */
export function buildTreeIndex(
  folders: readonly Folder[],
  requests: readonly HttpRequest[],
): TreeIndex {
  const index: TreeIndex = new Map();

  for (const folder of folders) {
    nodeFor(index, folder.collectionId, folder.parentId ?? '').folders.push(
      folder,
    );
  }

  for (const req of requests) {
    nodeFor(index, req.collectionId, req.folderId ?? '').requests.push(req);
  }

  return index;
}

/** Children of a parent, or a shared empty node when it has none. */
export function getChildren(
  index: TreeIndex,
  colId: string,
  parentId = '',
): TreeNode {
  return index.get(colId)?.get(parentId) ?? EMPTY_NODE;
}

/** Case-insensitive match on name, URL or method; an empty query matches. */
export function matchesQuery(req: HttpRequest, query: string): boolean {
  if (!query) return true;

  return (
    req.name.toLowerCase().includes(query) ||
    req.url.toLowerCase().includes(query) ||
    req.method.toLowerCase().includes(query)
  );
}

/** Ids of a folder and every nested descendant folder. */
export function collectFolderSubtreeIds(
  folders: readonly Folder[],
  rootId: string,
): string[] {
  const removed = new Set<string>([rootId]);
  let changed = true;

  while (changed) {
    changed = false;

    for (const folder of folders) {
      if (
        folder.parentId &&
        removed.has(folder.parentId) &&
        !removed.has(folder.id)
      ) {
        removed.add(folder.id);
        changed = true;
      }
    }
  }

  return Array.from(removed);
}

/** First free "Collection N" name so repeated creation never duplicates. */
export function nextCollectionName(existing: readonly string[]): string {
  const taken = new Set(existing);
  let n = existing.length + 1;

  while (taken.has(`Collection ${String(n)}`)) n += 1;

  return `Collection ${String(n)}`;
}

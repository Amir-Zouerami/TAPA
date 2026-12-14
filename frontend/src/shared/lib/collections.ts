import type { WorkspaceSnapshot } from '@/shared/types/domain';

/**
 * Fallback parent id used only by offline fixtures; real workspaces must
 * resolve a parent via `defaultCollectionId`.
 */
export const STARTER_COLLECTION_ID = 'col-starter';

/**
 * Picks the collection a new request should land in. Returns `null` when the
 * workspace has no collection so callers can block the save with a message
 * instead of writing a request with a dangling parent id.
 */
export function defaultCollectionId(
  snapshot: Pick<WorkspaceSnapshot, 'collections'> | null | undefined,
): string | null {
  return snapshot?.collections[0]?.id ?? null;
}

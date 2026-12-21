import type { CaptureProxyStatus } from '@/shared/types/domain';

import { STARTER_COLLECTION_ID } from './constants';

/**
 * The poll returns the whole capture list every tick; only replace state when
 * something visible changed so an idle proxy does not re-render its rows.
 */
export function proxyStatusChanged(
  prev: CaptureProxyStatus | null,
  next: CaptureProxyStatus,
): boolean {
  if (!prev) return true;

  return (
    prev.running !== next.running ||
    prev.port !== next.port ||
    prev.baseUrl !== next.baseUrl ||
    prev.entries.length !== next.entries.length ||
    prev.entries[prev.entries.length - 1]?.id !==
      next.entries[next.entries.length - 1]?.id
  );
}

/** Picks the chosen collection if it still exists, else the first, else the starter id. */
export function resolveCollectionId(
  collections: readonly { id: string }[],
  chosen: string,
): string {
  if (collections.some((c) => c.id === chosen)) return chosen;

  return collections[0]?.id ?? STARTER_COLLECTION_ID;
}

/** Tab id for inspecting a capture; uses the full id so entries never collide. */
export function captureTabId(entryId: string): string {
  return `req-${entryId}`;
}

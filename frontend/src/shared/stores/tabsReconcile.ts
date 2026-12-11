import type { HttpRequest } from '@/shared/types/domain';
import type { OpenTab } from '@/shared/stores/workspaceTypes';

export interface ReconcileResult {
  tabs: OpenTab[];
  activeTabId: string | null;
  removedIds: string[];
}

function reconcileTab(
  tab: OpenTab,
  saved: HttpRequest | undefined,
): OpenTab | null {
  if (saved) {
    // Never clobber local edits or an in-flight execution's request.
    const canSync = !tab.dirty && !tab.executingId;

    return {
      ...tab,
      request: canSync ? saved : tab.request,
      isNew: false,
      orphaned: false,
    };
  }

  // Never persisted (blank tab, deep link, history replay): absence is expected.
  if (tab.isNew || tab.executingId) return tab;

  // The saved request vanished (pull, import, restore). A clean tab is stale and
  // would resurrect the deleted request on the next save, so it is closed; a
  // dirty tab keeps the user's edits but is flagged so saving is deliberate.
  return tab.dirty ? { ...tab, orphaned: true } : null;
}

/**
 * Aligns open tabs with a fresh workspace snapshot: syncs clean tabs to the
 * saved copy, closes clean tabs whose request was deleted elsewhere and flags
 * dirty ones as orphaned. Pure so the policy can be unit tested.
 */
export function reconcileTabs(
  tabs: OpenTab[],
  savedRequests: HttpRequest[],
  activeTabId: string | null,
): ReconcileResult {
  const savedById = new Map(savedRequests.map((r) => [r.id, r]));
  const next: OpenTab[] = [];
  const removedIds: string[] = [];

  for (const tab of tabs) {
    const reconciled = reconcileTab(tab, savedById.get(tab.id));

    if (reconciled) {
      next.push(reconciled);
    } else {
      removedIds.push(tab.id);
    }
  }

  let nextActive = activeTabId;

  if (activeTabId && removedIds.includes(activeTabId)) {
    const oldIndex = tabs.findIndex((t) => t.id === activeTabId);
    const fallback =
      tabs.slice(oldIndex + 1).find((t) => !removedIds.includes(t.id)) ??
      tabs
        .slice(0, oldIndex)
        .reverse()
        .find((t) => !removedIds.includes(t.id));

    nextActive = fallback?.id ?? null;
  }

  return { tabs: next, activeTabId: nextActive, removedIds };
}

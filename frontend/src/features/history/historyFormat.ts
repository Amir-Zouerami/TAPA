import type { HistoryEntry } from '@/shared/types/domain';

/** Id of the seeded collection, used when replaying with no collections. */
export const STARTER_COLLECTION_ID = 'col-starter';

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** Case-insensitive match on the shown URL (resolved or raw), method, status. */
export function matchesHistoryQuery(entry: HistoryEntry, query: string) {
  const q = query.trim().toLowerCase();

  if (!q) return true;

  return (
    entry.url.toLowerCase().includes(q) ||
    (entry.resolvedUrl?.toLowerCase().includes(q) ?? false) ||
    entry.method.toLowerCase().includes(q) ||
    String(entry.statusCode).includes(q)
  );
}

export type StatusClass =
  'all' | 'success' | 'redirect' | 'client' | 'server' | 'failed';

export interface HistoryFilters {
  query: string;
  /** An HTTP method, or 'all'. */
  method: string;
  statusClass: StatusClass;
  pinnedOnly: boolean;
}

export const NO_HISTORY_FILTERS: HistoryFilters = {
  query: '',
  method: 'all',
  statusClass: 'all',
  pinnedOnly: false,
};

/** Which class a status code belongs to; 0 (or anything outside 100-599) means no response. */
export function statusClassOf(code: number): Exclude<StatusClass, 'all'> {
  if (code >= 200 && code < 300) return 'success';
  if (code >= 300 && code < 400) return 'redirect';
  if (code >= 400 && code < 500) return 'client';
  if (code >= 500 && code < 600) return 'server';

  return 'failed';
}

/** True when any filter narrows the list. */
export function hasActiveFilters(f: HistoryFilters): boolean {
  return (
    f.query.trim() !== '' ||
    f.method !== 'all' ||
    f.statusClass !== 'all' ||
    f.pinnedOnly
  );
}

export function filterHistory(
  entries: readonly HistoryEntry[],
  f: HistoryFilters,
): HistoryEntry[] {
  return entries.filter(
    (e) =>
      matchesHistoryQuery(e, f.query) &&
      (f.method === 'all' || e.method === f.method) &&
      (f.statusClass === 'all' ||
        statusClassOf(e.statusCode) === f.statusClass) &&
      (!f.pinnedOnly || e.pinned),
  );
}

/** Tone for a status code: 0 means the transport failed before a response. */
export function statusTone(code: number): 'ok' | 'neutral' | 'error' {
  if (code === 0 || code >= 400) return 'error';
  if (code >= 300 || code < 200) return 'neutral';

  return 'ok';
}

/** Short relative time such as "5 min ago"; falls back to the raw string. */
export function formatRelativeTime(iso: string, now = Date.now()): string {
  const then = Date.parse(iso);

  if (Number.isNaN(then)) return iso;

  const diff = Math.max(0, now - then);

  if (diff < MINUTE) return 'just now';
  if (diff < HOUR) return `${String(Math.floor(diff / MINUTE))} min ago`;
  if (diff < DAY) return `${String(Math.floor(diff / HOUR))} h ago`;

  return `${String(Math.floor(diff / DAY))} d ago`;
}

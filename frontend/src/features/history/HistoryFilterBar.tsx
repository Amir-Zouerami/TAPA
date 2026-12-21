import { HTTP_METHODS } from '@/shared/types/domain';
import { CustomSelect } from '@/shared/ui/CustomSelect';

import {
  type StatusClass,
  NO_HISTORY_FILTERS,
  type HistoryFilters,
} from './historyFormat';

const STATUS_CLASSES: readonly { value: StatusClass; label: string }[] = [
  { value: 'all', label: 'Any status' },
  { value: 'success', label: '2xx success' },
  { value: 'redirect', label: '3xx redirect' },
  { value: 'client', label: '4xx client error' },
  { value: 'server', label: '5xx server error' },
  { value: 'failed', label: 'No response' },
];

const CONTROL =
  'rounded-md border border-line bg-surface px-2 py-1.5 text-xs text-ink outline-none focus:border-accent';

interface HistoryFilterBarProps {
  filters: HistoryFilters;
  onChange: (next: HistoryFilters) => void;
  shown: number;
  total: number;
  filtering: boolean;
}

/** Search box plus method, status-class and pinned filters for the history list. */
export function HistoryFilterBar({
  filters,
  onChange,
  shown,
  total,
  filtering,
}: HistoryFilterBarProps) {
  const set = (patch: Partial<HistoryFilters>) => {
    onChange({ ...filters, ...patch });
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <input
          type="text"
          value={filters.query}
          onChange={(e) => {
            set({ query: e.target.value });
          }}
          aria-label="Filter history"
          placeholder="Filter by URL, method, or status code..."
          className={`${CONTROL} min-w-48 flex-1 px-3`}
        />

        <CustomSelect
          ariaLabel="Filter by method"
          value={filters.method}
          options={[
            { value: 'all', label: 'Any method' },
            ...HTTP_METHODS.map((m) => ({ value: m, label: m, mono: true })),
          ]}
          onChange={(method) => {
            set({ method });
          }}
          className="w-[140px]"
        />

        <CustomSelect<StatusClass>
          ariaLabel="Filter by status"
          value={filters.statusClass}
          options={STATUS_CLASSES}
          onChange={(statusClass) => {
            set({ statusClass });
          }}
          className="w-[155px]"
        />

        <label className="flex items-center gap-1.5 text-xs text-muted">
          <input
            type="checkbox"
            checked={filters.pinnedOnly}
            onChange={(e) => {
              set({ pinnedOnly: e.target.checked });
            }}
          />
          Pinned only
        </label>
      </div>

      {filtering && (
        <p
          className="flex items-center gap-2 text-xs text-subtle"
          role="status"
        >
          Showing {shown} of {total} entries
          <button
            type="button"
            onClick={() => {
              onChange(NO_HISTORY_FILTERS);
            }}
            className="text-accent hover:underline"
          >
            Clear filters
          </button>
        </p>
      )}
    </div>
  );
}

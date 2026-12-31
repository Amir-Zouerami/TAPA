import { Input } from '@/shared/ui/Input';
import { FieldLabel } from '@/shared/ui/Field';
import { Checkbox } from '@/shared/ui/Checkbox';
import { ActionButton } from '@/shared/ui/Button';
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
        <Input
          variant="control"
          type="text"
          value={filters.query}
          onChange={(e) => {
            set({ query: e.target.value });
          }}
          aria-label="Filter history"
          placeholder="Filter by URL, method, or status code..."
          className="min-w-48 flex-1 px-3"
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

        <FieldLabel variant="inlineXs">
          <Checkbox
            variant="native"
            checked={filters.pinnedOnly}
            onChange={(e) => {
              set({ pinnedOnly: e.target.checked });
            }}
          />
          Pinned only
        </FieldLabel>
      </div>

      {filtering && (
        <p
          className="flex items-center gap-2 text-xs text-subtle"
          role="status"
        >
          Showing {shown} of {total} entries
          <ActionButton
            onClick={() => {
              onChange(NO_HISTORY_FILTERS);
            }}
            className="text-accent hover:underline"
          >
            Clear filters
          </ActionButton>
        </p>
      )}
    </div>
  );
}

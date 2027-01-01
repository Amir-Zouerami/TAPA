import { Trash2 } from 'lucide-react';

import { ActionButton } from '@/shared/ui/Button';
import { sectionCardClassName } from '@/shared/ui/SectionCard';
import type { LoadTestReport, SavedLoadTestReport } from '@/shared/types/domain';

import type { LoadTestDraft, LoadTestHistoryEntry } from './loadTestStore';

interface RunChipProps {
  label: string;
  runReport: LoadTestReport;
  current: LoadTestReport | null;
  isBaseline: boolean;
  onSelect: () => void;
  onToggleBaseline: () => void;
  onDelete?: () => void;
  deleteLabel?: string;
}

function RunChip({
  label,
  runReport,
  current,
  isBaseline,
  onSelect,
  onToggleBaseline,
  onDelete,
  deleteLabel,
}: RunChipProps) {
  return (
    <div className="inline-flex items-center gap-1">
      <ActionButton
        onClick={onSelect}
        className={`rounded-md border px-2 py-0.5 font-mono text-[10.5px] transition-colors ${
          current === runReport
            ? 'border-accent bg-accent-soft text-accent-ink'
            : 'border-line bg-sunken text-muted hover:text-ink'
        }`}
      >
        {label} · {runReport.rps.toFixed(0)} rps
      </ActionButton>
      <ActionButton
        onClick={onToggleBaseline}
        className={`rounded px-1.5 py-0.5 text-[10px] font-semibold ${
          isBaseline ? 'bg-ok-soft text-ok-ink' : 'text-muted hover:text-ink'
        }`}
        title="Use as comparison baseline"
      >
        {isBaseline ? 'baseline' : 'pin'}
      </ActionButton>
      {onDelete && (
        <ActionButton
          aria-label={deleteLabel}
          onClick={onDelete}
          className="rounded p-0.5 text-muted hover:text-danger-ink"
        >
          <Trash2 className="h-3 w-3" />
        </ActionButton>
      )}
    </div>
  );
}

interface LoadTestRunsBarProps {
  history: LoadTestHistoryEntry[];
  savedReports: SavedLoadTestReport[];
  report: LoadTestReport | null;
  baselineId: string | null;
  patch: (next: Partial<LoadTestDraft>) => void;
  onDeleteSaved: (id: string) => void;
}

/** Recent in-session runs and saved reports, each selectable and pinnable as the baseline. */
export function LoadTestRunsBar({
  history,
  savedReports,
  report,
  baselineId,
  patch,
  onDeleteSaved,
}: LoadTestRunsBarProps) {
  return (
    <>
      {history.length > 1 && (
        <div className={`flex flex-wrap items-center gap-2 px-3 py-2 ${sectionCardClassName()}`}>
          <span className="text-[11px] font-semibold text-muted">Recent runs:</span>
          {history.map((h) => (
            <RunChip
              key={h.id}
              label={h.recordedAt}
              runReport={h.report}
              current={report}
              isBaseline={h.id === baselineId}
              onSelect={() => {
                patch({ report: h.report });
              }}
              onToggleBaseline={() => {
                patch({ baselineId: h.id === baselineId ? null : h.id });
              }}
            />
          ))}
        </div>
      )}

      {savedReports.length > 0 && (
        <div className={`flex flex-wrap items-center gap-2 px-3 py-2 ${sectionCardClassName()}`}>
          <span className="text-[11px] font-semibold text-muted">Saved reports:</span>
          {savedReports.map((s) => (
            <RunChip
              key={s.id}
              label={s.name}
              runReport={s.report}
              current={report}
              isBaseline={s.id === baselineId}
              onSelect={() => {
                patch({ report: s.report });
              }}
              onToggleBaseline={() => {
                patch({ baselineId: s.id === baselineId ? null : s.id });
              }}
              onDelete={() => {
                onDeleteSaved(s.id);
              }}
              deleteLabel={`Delete saved report ${s.name}`}
            />
          ))}
        </div>
      )}
    </>
  );
}

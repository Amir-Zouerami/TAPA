import { useRef } from 'react';
import { Table2 } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';

/** Matches the backend limit, so an oversized file is refused before it is read. */
export const MAX_RUN_DATA_BYTES = 4 * 1024 * 1024;

interface RunWithDataButtonProps {
  disabled: boolean;
  onRun: (data: string) => void;
}

/**
 * Runs a collection once per row of a CSV (header row names the variables) or
 * JSON (array of objects) file. Only the file's text is read; no path is kept.
 */
export function RunWithDataButton({ disabled, onRun }: RunWithDataButtonProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const handleFile = async (file: File) => {
    if (file.size > MAX_RUN_DATA_BYTES) {
      showToast('That data file is larger than 4 MB.', 'error');

      return;
    }

    try {
      const text = await file.text();

      if (text.trim() === '') {
        showToast('That data file is empty.', 'error');

        return;
      }

      onRun(text);
    } catch (err) {
      showToast(errorMessage(err, 'Could not read the data file'), 'error');
    }
  };

  return (
    <>
      <button
        type="button"
        disabled={disabled}
        onClick={() => {
          inputRef.current?.click();
        }}
        className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL} disabled:cursor-not-allowed disabled:opacity-40`}
        aria-label="Run collection with a data file"
        title="Run with Data File (CSV or JSON): one iteration per row, columns become {{variables}}"
      >
        <Table2 className="h-3 w-3" />
      </button>

      <input
        ref={inputRef}
        type="file"
        accept=".csv,.json,text/csv,application/json"
        hidden
        data-testid="run-data-input"
        onChange={(e) => {
          const file = e.target.files?.[0];

          // Allow choosing the same file again later.
          e.target.value = '';

          if (file) void handleFile(file);
        }}
      />
    </>
  );
}

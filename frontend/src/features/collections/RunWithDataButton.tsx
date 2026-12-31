import { useRef } from 'react';
import { Table2 } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { ActionButton } from '@/shared/ui/Button';
import { errorMessage } from '@/shared/lib/errors';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';

/** Matches the backend limit, so an oversized file is refused before it is read. */
export const MAX_RUN_DATA_BYTES = 4 * 1024 * 1024;

/**
 * File picking for "run with a data file": a hidden input plus the checks on what
 * was chosen. Render `input` once, call `open()` from any button or menu item.
 */
export function useRunDataFile(onRun: (data: string) => void) {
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

  const input = (
    <Input
      variant="bare"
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
  );

  return {
    input,
    open: () => {
      inputRef.current?.click();
    },
  };
}

interface RunWithDataButtonProps {
  disabled: boolean;
  onRun: (data: string) => void;
}

/** Icon button that runs a collection once per row of a CSV or JSON file. */
export function RunWithDataButton({ disabled, onRun }: RunWithDataButtonProps) {
  const { input, open } = useRunDataFile(onRun);

  return (
    <>
      <ActionButton
        disabled={disabled}
        onClick={open}
        className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL} disabled:cursor-not-allowed disabled:opacity-40`}
        aria-label="Run collection with a data file"
        title="Run with Data File (CSV or JSON): one iteration per row, columns become {{variables}}"
      >
        <Table2 className="h-3 w-3" />
      </ActionButton>
      {input}
    </>
  );
}

import { Copy } from 'lucide-react';

import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';

interface RowDuplicateButtonProps {
  noun: string;
  onDuplicate: () => void;
}

/** Copies the row (and everything inside it) next to the original. */
export function RowDuplicateButton({
  noun,
  onDuplicate,
}: RowDuplicateButtonProps) {
  return (
    <button
      type="button"
      onClick={onDuplicate}
      aria-label={`Duplicate ${noun}`}
      title={`Duplicate ${noun}`}
      className={`${ROW_ACTION_BUTTON} ${ROW_ACTION_REVEAL}`}
    >
      <Copy className="h-3 w-3" />
    </button>
  );
}

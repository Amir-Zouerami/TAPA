import { Trash2 } from 'lucide-react';

import { ROW_ACTION_BUTTON, ROW_ACTION_REVEAL } from './constants';

interface RowDeleteButtonProps {
  noun: string;
  confirming: boolean;
  onDelete: () => void;
  onBlur: () => void;
}

/** Trash button that needs a second click; stays visible while armed. */
export function RowDeleteButton({
  noun,
  confirming,
  onDelete,
  onBlur,
}: RowDeleteButtonProps) {
  const label = `Delete ${noun}`;

  return (
    <button
      type="button"
      onClick={onDelete}
      onBlur={onBlur}
      aria-label={confirming ? `Confirm ${label.toLowerCase()}` : label}
      title={
        confirming ? `Click again to confirm: ${label.toLowerCase()}` : label
      }
      className={`${ROW_ACTION_BUTTON} ${
        confirming
          ? 'font-semibold text-danger-ink'
          : `${ROW_ACTION_REVEAL} hover:text-danger-ink`
      }`}
    >
      <Trash2 className="h-3 w-3" />
    </button>
  );
}

import { useRef, useState } from 'react';

import { Input } from '@/shared/ui/Input';

interface InlineRenameProps {
  initial: string;
  ariaLabel: string;
  onCommit: (name: string) => void;
  onCancel: () => void;
  className?: string;
}

/** Name input that replaces a row's label: Enter or blur keeps the name, Escape cancels. */
export function InlineRename({
  initial,
  ariaLabel,
  onCommit,
  onCancel,
  className = '',
}: InlineRenameProps) {
  const [name, setName] = useState(initial);
  const doneRef = useRef(false);

  const finish = (save: boolean) => {
    // Escape unmounts the input, which can fire blur; this keeps that blur from saving.
    if (doneRef.current) return;
    doneRef.current = true;

    if (save) onCommit(name);
    else onCancel();
  };

  return (
    <Input
      variant="bare"
      autoFocus
      type="text"
      aria-label={ariaLabel}
      value={name}
      onFocus={(e) => {
        e.currentTarget.select();
      }}
      onChange={(e) => {
        setName(e.target.value);
      }}
      onBlur={() => {
        finish(true);
      }}
      onKeyDown={(e) => {
        e.stopPropagation();
        if (e.key === 'Enter') finish(true);
        else if (e.key === 'Escape') finish(false);
      }}
      onClick={(e) => {
        e.stopPropagation();
      }}
      className={`min-w-0 flex-1 rounded border border-accent bg-canvas px-1 py-0.5 text-xs text-ink outline-none ${className}`}
    />
  );
}

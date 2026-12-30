import { useRef, useEffect } from 'react';

import { Button } from './Button';
import { DialogFooter } from './DialogFrame';

interface ConfirmDialogProps {
  open: boolean;
  title: string;
  description: string;
  detail?: string;
  tone?: 'default' | 'warn' | 'danger';
  confirmLabel: string;
  cancelLabel?: string;
  onConfirm: () => void;
  onCancel: () => void;
}

/**
 * Keyboard-accessible confirmation modal for destructive or bulk actions.
 * Always places initial focus on the safe (Cancel) button; arrow keys move
 * between buttons, Enter activates the focused button, and Escape cancels.
 */
export function ConfirmDialog({
  open,
  title,
  description,
  detail,
  tone = 'default',
  confirmLabel,
  cancelLabel = 'Cancel',
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  const cancelRef = useRef<HTMLButtonElement>(null);
  const confirmRef = useRef<HTMLButtonElement>(null);
  const onCancelRef = useRef(onCancel);

  useEffect(() => {
    onCancelRef.current = onCancel;
  });

  useEffect(() => {
    if (!open) return;

    cancelRef.current?.focus();

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        onCancelRef.current();
      } else if (e.key === 'ArrowRight' || e.key === 'ArrowDown') {
        e.preventDefault();
        if (document.activeElement === cancelRef.current) {
          confirmRef.current?.focus();
        } else {
          cancelRef.current?.focus();
        }
      } else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') {
        e.preventDefault();
        if (document.activeElement === confirmRef.current) {
          cancelRef.current?.focus();
        } else {
          confirmRef.current?.focus();
        }
      }
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [open]);

  if (!open) return null;

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title}
      onClick={onCancel}
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6"
    >
      <div
        onClick={(e) => {
          e.stopPropagation();
        }}
        className="w-full max-w-md rounded-2xl border border-line-strong bg-surface p-6 shadow-modal"
      >
        <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
          {title}
        </h2>
        <p className="mt-2 text-[13.5px] leading-relaxed text-muted">
          {description}
        </p>

        {detail && (
          <div
            className={
              tone === 'danger'
                ? 'mt-3 rounded-md border-l-[3px] border-danger bg-danger-soft px-3 py-2.5 text-[12.5px] text-danger-ink'
                : 'mt-3 rounded-md border-l-[3px] border-warn bg-warn-soft px-3 py-2.5 text-[12.5px] text-warn-ink'
            }
          >
            {detail}
          </div>
        )}

        <DialogFooter className="mt-5 flex items-center justify-end gap-2">
          <Button ref={cancelRef} onClick={onCancel}>
            {cancelLabel}
          </Button>
          <Button
            ref={confirmRef}
            onClick={onConfirm}
            variant={tone === 'danger' ? 'danger' : 'primary'}
          >
            {confirmLabel}
          </Button>
        </DialogFooter>
      </div>
    </div>
  );
}

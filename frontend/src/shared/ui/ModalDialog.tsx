import { useRef, useEffect, type ReactNode } from 'react';

interface ModalDialogProps {
  label: string;
  onClose: () => void;
  children: ReactNode;
  className?: string;
}

/**
 * Modal built on the native `<dialog>` element, which provides the focus
 * trap, Escape handling, inert background and focus restoration. Mount it
 * only while open.
 */
export function ModalDialog({
  label,
  onClose,
  children,
  className = '',
}: ModalDialogProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;

    if (!dialog) return;
    if (!dialog.open && typeof dialog.showModal === 'function') {
      dialog.showModal();
    }

    return () => {
      if (dialog.open) dialog.close();
    };
  }, []);

  return (
    <dialog
      ref={ref}
      aria-label={label}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => {
        // A click on the dialog element itself is a click on the backdrop.
        if (e.target === e.currentTarget) onClose();
      }}
      className={`m-auto max-h-[85vh] w-full rounded-xl border border-line bg-surface p-0 text-ink shadow-modal backdrop:bg-overlay ${className}`}
    >
      <div className="flex max-h-[85vh] flex-col">{children}</div>
    </dialog>
  );
}

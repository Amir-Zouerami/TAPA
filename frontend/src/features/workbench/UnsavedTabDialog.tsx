import { ModalDialog } from '@/shared/ui/ModalDialog';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { buttonDanger, buttonSecondary } from './styles';

/** Confirms closing a tab that has unsaved edits. */
export function UnsavedTabDialog() {
  const pendingId = useWorkspaceStore((s) => s.pendingCloseTabId);
  const tabName = useWorkspaceStore(
    (s) => s.tabs.find((t) => t.id === s.pendingCloseTabId)?.request.name,
  );
  const confirmCloseTab = useWorkspaceStore((s) => s.confirmCloseTab);
  const cancelCloseTab = useWorkspaceStore((s) => s.cancelCloseTab);

  if (!pendingId || tabName === undefined) return null;

  return (
    <ModalDialog
      label="Unsaved Tab Changes"
      onClose={cancelCloseTab}
      className="max-w-sm"
    >
      <div className="p-4">
        <h3 className="text-sm font-semibold text-ink">
          Unsaved changes in &ldquo;{tabName}&rdquo;
        </h3>
        <p className="mt-1.5 text-xs text-subtle">
          Close this tab and discard your unsaved edits, or keep editing to
          save?
        </p>

        <div className="mt-4 flex justify-end gap-2 text-xs">
          <button
            type="button"
            onClick={cancelCloseTab}
            className={buttonSecondary}
          >
            Keep Open
          </button>
          <button
            type="button"
            onClick={confirmCloseTab}
            className={buttonDanger}
          >
            Discard &amp; Close
          </button>
        </div>
      </div>
    </ModalDialog>
  );
}

import { Button } from '@/shared/ui/Button';
import { DialogFrame } from '@/shared/ui/DialogFrame';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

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
    <DialogFrame
      label="Unsaved Tab Changes"
      onClose={cancelCloseTab}
      className="max-w-sm"
      bodyClassName="p-4"
    >
      <h3 className="text-sm font-semibold text-ink">
        Unsaved changes in &ldquo;{tabName}&rdquo;
      </h3>
      <p className="mt-1.5 text-xs text-subtle">
        Close this tab and discard your unsaved edits, or keep editing to
        save?
      </p>

      <div className="mt-4 flex justify-end gap-2">
        <Button onClick={cancelCloseTab}>Keep Open</Button>
        <Button onClick={confirmCloseTab} variant="danger">
          Discard &amp; Close
        </Button>
      </div>
    </DialogFrame>
  );
}

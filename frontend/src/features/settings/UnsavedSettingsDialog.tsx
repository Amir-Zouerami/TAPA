import { useState } from 'react';

import { btn } from '@/shared/ui/buttonStyles';
import { ModalDialog } from '@/shared/ui/ModalDialog';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useSettingsDraftStore } from './useSettingsDraftStore';
import { useDraftSettings, saveSettingsDraft } from './useSettingsSave';

/**
 * Asks what to do with unsaved settings when the user leaves Settings (Ctrl+W, the
 * sidebar, the palette): save them, throw them away, or keep editing. Names each
 * setting that was changed.
 */
export function UnsavedSettingsDialog() {
  const pending = useWorkspaceStore((s) => s.pendingLeave);
  if (pending === null) return null;

  return <UnsavedSettingsForm />;
}

function UnsavedSettingsForm() {
  const cancelLeave = useWorkspaceStore((s) => s.cancelLeave);
  const confirmLeave = useWorkspaceStore((s) => s.confirmLeave);
  const { changes } = useDraftSettings();
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    const ok = await saveSettingsDraft();
    setBusy(false);
    if (ok) confirmLeave();
  };

  const discard = () => {
    useSettingsDraftStore.getState().reset();
    confirmLeave();
  };

  return (
    <ModalDialog
      label="Unsaved settings"
      onClose={cancelLeave}
      className="max-w-md"
    >
      <div className="flex flex-col gap-4 p-6">
        <div>
          <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
            Save your settings changes?
          </h2>
          <p className="mt-1 text-[13px] text-muted">
            {changes.length === 1
              ? 'This setting was changed and not saved:'
              : `${String(changes.length)} settings were changed and not saved:`}
          </p>
        </div>

        <ul className="max-h-48 overflow-y-auto rounded-lg bg-sunken px-4 py-3 text-[13px] text-ink">
          {changes.map((name) => (
            <li key={name} className="list-disc py-0.5 marker:text-accent">
              {name}
            </li>
          ))}
        </ul>

        <div className="flex flex-wrap justify-end gap-2.5">
          <button
            type="button"
            disabled={busy}
            onClick={cancelLeave}
            className={btn.secondary}
          >
            Keep editing
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={discard}
            className={btn.danger}
          >
            Discard
          </button>
          <button
            type="button"
            disabled={busy}
            autoFocus
            onClick={() => {
              void save();
            }}
            className={btn.primary}
          >
            Save
          </button>
        </div>
      </div>
    </ModalDialog>
  );
}

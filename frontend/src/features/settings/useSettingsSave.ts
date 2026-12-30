import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useSettingsDraftStore } from './useSettingsDraftStore';
import {
  applyEdits,
  errorMessage,
  describeSettingsChanges,
} from './settingsLogic';

/** The settings the Settings pages are showing: what is saved with the draft laid over it. */
export function useDraftSettings() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const draft = useSettingsDraftStore();
  const settings = snapshot ? applyEdits(snapshot.settings, draft.edits) : null;

  const changes = snapshot
    ? describeSettingsChanges(
        snapshot.settings,
        settings ?? snapshot.settings,
        {
          byobToken: draft.byobToken,
          clearByobToken: draft.clearByobToken,
          byobPassphrase: draft.byobPassphrase,
          clearByobPassphrase: draft.clearByobPassphrase,
        },
      )
    : [];

  return { settings, changes, draft };
}

/**
 * Writes the settings draft (and any BYOB secrets typed into it) to the backend, then
 * clears the draft. Resolves true when everything was saved; on failure it shows the
 * reason, keeps the draft, and resolves false.
 */
export async function saveSettingsDraft(): Promise<boolean> {
  const { transport, snapshot, refreshSnapshot, showToast } =
    useWorkspaceStore.getState();
  if (!transport || !snapshot) return false;

  const draft = useSettingsDraftStore.getState();
  const settings = applyEdits(snapshot.settings, draft.edits);

  try {
    if (draft.clearByobToken) {
      await transport.setByobToken('');
    } else if (draft.byobToken.trim()) {
      await transport.setByobToken(draft.byobToken.trim());
    }

    if (draft.clearByobPassphrase) {
      await transport.setByobPassphrase('');
    } else if (draft.byobPassphrase.trim()) {
      await transport.setByobPassphrase(draft.byobPassphrase.trim());
    }

    await transport.saveSettings(settings);
    await refreshSnapshot();
    draft.reset();
    showToast('Preferences saved', 'success');

    return true;
  } catch (err) {
    showToast(errorMessage(err, 'Failed to save settings'), 'error');

    return false;
  }
}

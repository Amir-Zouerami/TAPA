import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  WORKSPACE_COLOR_PRESETS,
  useWorkspaceProfilesStore,
} from '@/shared/stores/useWorkspaceProfilesStore';

import { LABEL_CLASS, SECTION_CLASS } from './fieldStyles';

const BUTTON_CLASS =
  'h-8 rounded-[9px] border border-line-strong px-3 text-[12.5px] font-semibold text-ink hover:bg-sunken';

function openWorkspaceDialog(mode: 'create' | 'edit') {
  window.dispatchEvent(
    new CustomEvent('tapa:workspace-dialog', { detail: { mode } }),
  );
}

/**
 * The current workspace: its name, the colour it shows in the status bar, and a way
 * to rename it or start another. A colour change applies at once.
 */
export function WorkspaceSection() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const profiles = useWorkspaceProfilesStore((s) => s.profiles);
  const activeId = useWorkspaceProfilesStore((s) => s.activeId);
  const updateProfile = useWorkspaceProfilesStore((s) => s.updateProfile);
  const [busy, setBusy] = useState(false);

  const active = profiles.find((p) => p.id === activeId) ?? profiles[0];
  if (!active) return null;

  const handleColor = async (color: string) => {
    if (!transport || busy || color === active.color) return;

    setBusy(true);
    try {
      await updateProfile(transport, active.id, active.name, color);
      showToast('Workspace colour changed', 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Could not change the colour'), 'error');
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className={`flex flex-col gap-5 ${SECTION_CLASS}`}>
      <p className="text-[13px] text-muted">
        Each workspace keeps its own collections, environments and history, and
        can have its own colour. The colour shows in the status bar so you never
        mix workspaces up.
      </p>

      <div className="flex flex-wrap items-center gap-3">
        <span
          aria-hidden
          className="h-3 w-3 shrink-0 rounded-full"
          style={{ background: active.color || 'var(--cl-accent)' }}
        />
        <b className="text-[14px] text-ink">{active.name}</b>
        <button
          type="button"
          className={BUTTON_CLASS}
          onClick={() => {
            openWorkspaceDialog('edit');
          }}
        >
          Edit workspace…
        </button>
        <button
          type="button"
          className={BUTTON_CLASS}
          onClick={() => {
            openWorkspaceDialog('create');
          }}
        >
          New workspace…
        </button>
      </div>

      <div className="flex flex-col gap-2">
        <span className={LABEL_CLASS}>Colour</span>
        <div className="flex flex-wrap gap-2">
          {WORKSPACE_COLOR_PRESETS.map((preset) => {
            const selected = active.color === preset.value;
            return (
              <button
                key={preset.label}
                type="button"
                aria-pressed={selected}
                disabled={busy}
                onClick={() => {
                  void handleColor(preset.value);
                }}
                className={`inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 text-[12px] font-semibold transition-colors disabled:opacity-60 ${
                  selected
                    ? 'border-accent bg-accent-soft text-accent-ink'
                    : 'border-line text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                {preset.value ? (
                  <span
                    className="h-3 w-3 rounded-full"
                    style={{ background: preset.value }}
                  />
                ) : (
                  <span className="h-3 w-3 rounded-full border border-line-strong bg-sunken" />
                )}
                <span>{preset.label}</span>
              </button>
            );
          })}
        </div>
        <p className="text-[12px] text-muted">
          Auto follows your accent colour from Appearance.
        </p>
      </div>
    </section>
  );
}

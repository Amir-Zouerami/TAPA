import { useState, useEffect } from 'react';

import { Input } from '@/shared/ui/Input';
import { FieldLabel } from '@/shared/ui/Field';
import { Chip, Button } from '@/shared/ui/Button';
import { errorMessage } from '@/shared/lib/errors';
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { DialogBody, DialogFooter } from '@/shared/ui/DialogFrame';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  WORKSPACE_COLOR_PRESETS,
  useWorkspaceProfilesStore,
} from '@/shared/stores/useWorkspaceProfilesStore';

interface WorkspaceDialogDetail {
  mode: 'create' | 'edit';
}

/**
 * Modal for creating, renaming, recolouring, or deleting real isolated
 * workspaces backed by separate SQLite databases and keychain scopes.
 */
export function WorkspaceDialog() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const profiles = useWorkspaceProfilesStore((s) => s.profiles);
  const activeId = useWorkspaceProfilesStore((s) => s.activeId);
  const createAndSwitch = useWorkspaceProfilesStore((s) => s.createAndSwitch);
  const updateProfile = useWorkspaceProfilesStore((s) => s.updateProfile);
  const deleteProfile = useWorkspaceProfilesStore((s) => s.deleteProfile);

  const [mode, setMode] = useState<'closed' | 'create' | 'edit'>('closed');
  const [name, setName] = useState('');
  const [color, setColor] = useState('');
  const [busy, setBusy] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const active = profiles.find((p) => p.id === activeId) ?? profiles[0];

  useEffect(() => {
    const onOpen = (e: Event) => {
      const detail = (e as CustomEvent<WorkspaceDialogDetail | null>).detail;
      const current = useWorkspaceProfilesStore.getState();
      const act =
        current.profiles.find((p) => p.id === current.activeId) ??
        current.profiles[0];

      if (detail?.mode === 'edit' && act) {
        setName(act.name);
        setColor(act.color);
        setMode('edit');
      } else {
        setName('');
        setColor('');
        setMode('create');
      }
    };
    window.addEventListener('tapa:workspace-dialog', onOpen);
    return () => {
      window.removeEventListener('tapa:workspace-dialog', onOpen);
    };
  }, []);

  useEffect(() => {
    if (mode === 'closed' || confirmDelete) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setMode('closed');
      }
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [mode, confirmDelete]);

  if (mode === 'closed') return null;

  const handleSubmit = async () => {
    const trimmed = name.trim();
    if (!trimmed || !transport || busy) return;

    setBusy(true);
    try {
      if (mode === 'create') {
        await createAndSwitch(transport, trimmed, color);
        showToast(`Created workspace "${trimmed}"`, 'success');
      } else if (active) {
        await updateProfile(transport, active.id, trimmed, color);
        showToast(`Updated workspace "${trimmed}"`, 'success');
      }
      setMode('closed');
    } catch (err) {
      showToast(errorMessage(err, 'Workspace operation failed'), 'error');
    } finally {
      setBusy(false);
    }
  };

  const handleDelete = async () => {
    if (!active || !transport || busy) return;

    setBusy(true);
    try {
      await deleteProfile(transport, active.id);
      showToast(`Deleted workspace "${active.name}"`, 'info');
      setConfirmDelete(false);
      setMode('closed');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete workspace'), 'error');
      setConfirmDelete(false);
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div
        role="dialog"
        aria-modal="true"
        aria-label={mode === 'create' ? 'New workspace' : 'Workspace settings'}
        onClick={() => {
          setMode('closed');
        }}
        className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6"
      >
        <div
          onClick={(e) => {
            e.stopPropagation();
          }}
          className="w-full max-w-md rounded-2xl border border-line-strong bg-surface p-6 shadow-modal"
        >
          <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
            {mode === 'create' ? 'New workspace' : 'Workspace settings'}
          </h2>
          <p className="mt-1 text-[13px] text-muted">
            Each workspace keeps its own database, collections, environments,
            history, and keychain secret scope.
          </p>

          <DialogBody className="mt-4 flex flex-col gap-4">
            <FieldLabel variant="stack">
              <span className="text-[12px] font-semibold text-muted">Name</span>
              <Input
                type="text"
                autoFocus
                value={name}
                placeholder="e.g. Billing Core API"
                onChange={(e) => {
                  setName(e.target.value);
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    void handleSubmit();
                  }
                }}
              />
            </FieldLabel>

            <div className="flex flex-col gap-2">
              <span className="text-[12px] font-semibold text-muted">
                Status bar colour
              </span>
              <div className="flex flex-wrap gap-2">
                {WORKSPACE_COLOR_PRESETS.map((preset) => {
                  const selected = color === preset.value;
                  return (
                    <Chip
                      key={preset.label}
                      outlined
                      onClick={() => {
                        setColor(preset.value);
                      }}
                      pressed={selected}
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
                    </Chip>
                  );
                })}
              </div>
            </div>
          </DialogBody>

          <DialogFooter className="mt-6 flex items-center justify-between gap-2">
            {mode === 'edit' &&
            profiles.length > 1 &&
            active &&
            active.id !== 'default' ? (
              <Button
                disabled={busy}
                onClick={() => {
                  setConfirmDelete(true);
                }}
                variant="danger"
              >
                Delete workspace
              </Button>
            ) : (
              <div />
            )}

            <div className="flex items-center gap-2">
              <Button
                onClick={() => {
                  setMode('closed');
                }}
              >
                Cancel
              </Button>
              <Button
                disabled={name.trim() === '' || busy}
                onClick={() => {
                  void handleSubmit();
                }}
                variant="primary"
              >
                {mode === 'create' ? 'Create' : 'Save'}
              </Button>
            </div>
          </DialogFooter>
        </div>
      </div>

      <ConfirmDialog
        open={confirmDelete}
        title={`Delete "${active?.name ?? ''}"?`}
        description="This permanently deletes this workspace's database folder and all of its collections, environments, and history."
        tone="danger"
        confirmLabel="Delete workspace"
        onConfirm={() => {
          void handleDelete();
        }}
        onCancel={() => {
          setConfirmDelete(false);
        }}
      />
    </>
  );
}

import { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { FieldLabel } from '@/shared/ui/Field';
import { DialogFrame } from '@/shared/ui/DialogFrame';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { Collection } from '@/shared/types/domain';
import { Button, IconButton } from '@/shared/ui/Button';

interface CollectionSettingsDialogProps {
  collection: Collection;
  onSave: (draft: Collection) => void;
  onClose: () => void;
}

/**
 * Edits the user-facing fields of one collection. The parent merges the draft
 * onto the freshest stored copy, so fields not shown here are never rewritten
 * from a stale snapshot taken when the dialog opened.
 */
export function CollectionSettingsDialog({
  collection,
  onSave,
  onClose,
}: CollectionSettingsDialogProps) {
  const [draft, setDraft] = useState(collection);
  const [revealToken, setRevealToken] = useState(false);

  const authType = draft.sharedAuth.type;
  const otherAuth = authType !== 'none' && authType !== 'bearer';

  return (
    <DialogFrame
      label="Collection Settings"
      onClose={onClose}
      className="max-w-xl"
      headerClassName="flex items-center justify-between gap-3 border-b border-line px-5 py-4"
      bodyClassName="flex flex-1 flex-col gap-5 overflow-y-auto p-5 text-[13px]"
      footerClassName="flex justify-end border-t border-line px-5 py-3.5"
      footer={
        <Button
          onClick={() => {
            onSave(draft);
          }}
          variant="primary"
        >
          Save Collection
        </Button>
      }
      header={
        <>
          <h3 className="text-[15px] font-extrabold text-ink">
            Collection Settings — {collection.name}
          </h3>

          <Button onClick={onClose} size="sm">
            Cancel
          </Button>
        </>
      }
    >
        <FieldLabel variant="stack">
          <span className="text-[12.5px] font-semibold text-muted">Name</span>
          <Input
            type="text"
            value={draft.name}
            onChange={(e) => {
              setDraft({ ...draft, name: e.target.value });
            }}
          />
        </FieldLabel>

        {draft.schematicaInstanceId && (
          <div className="flex flex-col gap-1.5">
            <span className="text-[12.5px] font-semibold text-muted">
              Schematica Sync Mode
            </span>
            <CustomSelect
              ariaLabel="Schematica Sync Mode"
              value={draft.syncMode ?? 'manual'}
              options={[
                { value: 'manual', label: 'Manual Pull' },
                { value: 'auto', label: 'Auto-Sync on Open' },
                { value: 'readonly', label: 'Read-Only Contract' },
              ]}
              onChange={(syncMode) => {
                setDraft({
                  ...draft,
                  syncMode: syncMode as Collection['syncMode'],
                });
              }}
              menuMinWidth="220px"
            />
          </div>
        )}

        <div className="flex flex-col gap-1.5">
          <FieldLabel htmlFor="collection-shared-token">
            Shared Bearer Token (inherited by requests)
          </FieldLabel>

          <div className="flex items-center gap-2">
            <Input
              mono
              id="collection-shared-token"
              type={revealToken ? 'text' : 'password'}
              autoComplete="off"
              disabled={otherAuth}
              value={draft.sharedAuth.bearerToken ?? ''}
              onChange={(e) => {
                const token = e.target.value;

                setDraft({
                  ...draft,
                  sharedAuth: token
                    ? {
                        ...draft.sharedAuth,
                        type: 'bearer',
                        bearerToken: token,
                      }
                    : { type: 'none' },
                });
              }}
              placeholder="Optional shared {{token}}"
              className="min-w-0 flex-1"
            />

            <IconButton
              aria-label={revealToken ? 'Hide token' : 'Show token'}
              aria-pressed={revealToken}
              onClick={() => {
                setRevealToken((v) => !v);
              }}
            >
              {revealToken ? (
                <EyeOff className="h-4 w-4" />
              ) : (
                <Eye className="h-4 w-4" />
              )}
            </IconButton>
          </div>

          {otherAuth && (
            <div className="mt-1 flex flex-wrap items-center justify-between gap-3 rounded-lg bg-warn-soft px-3.5 py-3 text-warn-ink">
              <span>
                Shared auth is currently <b>{authType}</b> and cannot be edited
                here.
              </span>
              <Button
                onClick={() => {
                  setDraft({ ...draft, sharedAuth: { type: 'none' } });
                }}
                size="sm"
                variant="danger"
              >
                Clear shared auth
              </Button>
            </div>
          )}
        </div>

        <p className="text-[12.5px] text-muted">
          Variables and shared headers have their own page: Environments →
          Collections.
        </p>
    </DialogFrame>
  );
}

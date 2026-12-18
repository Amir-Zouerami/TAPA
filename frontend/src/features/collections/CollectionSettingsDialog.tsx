import { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';

import { ModalDialog } from '@/shared/ui/ModalDialog';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { Collection } from '@/shared/types/domain';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';

interface CollectionSettingsDialogProps {
  collection: Collection;
  onSave: (draft: Collection) => void;
  onClose: () => void;
}

const INPUT_CLASS =
  'rounded border border-line bg-canvas px-2.5 py-1.5 text-ink outline-none focus:border-accent focus-visible:outline-2 focus-visible:outline-accent';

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
    <ModalDialog
      label="Collection Settings"
      onClose={onClose}
      className="max-w-xl"
    >
      <div className="flex items-center justify-between border-b border-line px-4 py-3">
        <h3 className="text-sm font-semibold text-ink">
          Collection Settings — {collection.name}
        </h3>

        <button
          type="button"
          onClick={onClose}
          className="rounded border border-line px-2.5 py-1 text-xs text-muted"
        >
          Cancel
        </button>
      </div>

      <div className="flex flex-1 flex-col gap-4 overflow-y-auto p-4 text-xs">
        <label className="flex flex-col gap-1">
          <span className="font-medium text-muted">Name</span>
          <input
            type="text"
            value={draft.name}
            onChange={(e) => {
              setDraft({ ...draft, name: e.target.value });
            }}
            className={INPUT_CLASS}
          />
        </label>

        {draft.schematicaInstanceId && (
          <div className="flex flex-col gap-1">
            <span className="font-medium text-muted">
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

        <div className="flex flex-col gap-1">
          <label
            htmlFor="collection-shared-token"
            className="font-medium text-muted"
          >
            Shared Bearer Token (inherited by requests)
          </label>

          <div className="flex items-center gap-1">
            <input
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
              className={`${INPUT_CLASS} min-w-0 flex-1 font-mono disabled:opacity-50`}
            />

            <button
              type="button"
              onClick={() => {
                setRevealToken((v) => !v);
              }}
              aria-label={revealToken ? 'Hide token' : 'Show token'}
              aria-pressed={revealToken}
              className="rounded p-1.5 text-subtle hover:bg-sunken hover:text-ink"
            >
              {revealToken ? (
                <EyeOff className="h-3.5 w-3.5" />
              ) : (
                <Eye className="h-3.5 w-3.5" />
              )}
            </button>
          </div>

          {otherAuth && (
            <p className="flex items-center gap-2 text-warn-ink">
              Shared auth is currently {authType} and cannot be edited here.
              <button
                type="button"
                onClick={() => {
                  setDraft({ ...draft, sharedAuth: { type: 'none' } });
                }}
                className="rounded border border-line px-2 py-0.5 text-muted hover:bg-sunken"
              >
                Clear shared auth
              </button>
            </p>
          )}
        </div>

        <div>
          <h4 className="mb-1.5 font-semibold text-muted">
            Shared Headers
          </h4>
          <KeyValueTable
            rows={draft.sharedHeaders}
            onChange={(sharedHeaders) => {
              setDraft({ ...draft, sharedHeaders });
            }}
            keyPlaceholder="Header"
            emptyLabel="No collection headers"
            allowSecretToggle
          />
        </div>

        <div>
          <h4 className="mb-1.5 font-semibold text-muted">
            Collection Variables
          </h4>
          <KeyValueTable
            rows={draft.variables}
            onChange={(variables) => {
              setDraft({ ...draft, variables });
            }}
            keyPlaceholder="Variable"
            emptyLabel="No collection variables"
            allowSecretToggle
          />
        </div>
      </div>

      <div className="flex justify-end border-t border-line px-4 py-2.5">
        <button
          type="button"
          onClick={() => {
            onSave(draft);
          }}
          className="rounded-md bg-accent px-3.5 py-1.5 text-xs font-semibold text-on-accent"
        >
          Save Collection
        </button>
      </div>
    </ModalDialog>
  );
}

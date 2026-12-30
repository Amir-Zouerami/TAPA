import { useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';

import { ModalDialog } from '@/shared/ui/ModalDialog';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { Collection } from '@/shared/types/domain';

interface CollectionSettingsDialogProps {
  collection: Collection;
  onSave: (draft: Collection) => void;
  onClose: () => void;
}

const INPUT_CLASS =
  'h-9 rounded-lg border border-transparent bg-sunken px-3 text-[13px] text-ink outline-none focus:border-accent/60 focus-visible:outline-2 focus-visible:outline-accent';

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
      <div className="flex items-center justify-between gap-3 border-b border-line px-5 py-4">
        <h3 className="text-[15px] font-extrabold text-ink">
          Collection Settings — {collection.name}
        </h3>

        <button
          type="button"
          onClick={onClose}
          className="h-9 rounded-[9px] border border-line-strong px-3.5 text-[13px] font-bold text-ink hover:bg-sunken"
        >
          Cancel
        </button>
      </div>

      <div className="flex flex-1 flex-col gap-5 overflow-y-auto p-5 text-[13px]">
        <label className="flex flex-col gap-1.5">
          <span className="text-[12.5px] font-semibold text-muted">Name</span>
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
          <label
            htmlFor="collection-shared-token"
            className="text-[12.5px] font-semibold text-muted"
          >
            Shared Bearer Token (inherited by requests)
          </label>

          <div className="flex items-center gap-2">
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
              className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-subtle hover:bg-sunken hover:text-ink"
            >
              {revealToken ? (
                <EyeOff className="h-4 w-4" />
              ) : (
                <Eye className="h-4 w-4" />
              )}
            </button>
          </div>

          {otherAuth && (
            <div className="mt-1 flex flex-wrap items-center justify-between gap-3 rounded-lg bg-warn-soft px-3.5 py-3 text-warn-ink">
              <span>
                Shared auth is currently <b>{authType}</b> and cannot be edited
                here.
              </span>
              <button
                type="button"
                onClick={() => {
                  setDraft({ ...draft, sharedAuth: { type: 'none' } });
                }}
                className="inline-flex h-8 shrink-0 items-center rounded-[9px] border border-warn-ink/40 px-3 text-[12.5px] font-bold text-warn-ink hover:bg-surface/40"
              >
                Clear shared auth
              </button>
            </div>
          )}
        </div>

        <p className="text-[12.5px] text-muted">
          Variables and shared headers have their own page: Environments →
          Collections.
        </p>
      </div>

      <div className="flex justify-end border-t border-line px-5 py-3.5">
        <button
          type="button"
          onClick={() => {
            onSave(draft);
          }}
          className="h-9 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white hover:brightness-110"
        >
          Save Collection
        </button>
      </div>
    </ModalDialog>
  );
}

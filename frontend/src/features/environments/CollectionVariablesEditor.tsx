import { Save } from 'lucide-react';

import { btn } from '@/shared/ui/buttonStyles';
import type { Collection } from '@/shared/types/domain';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';

interface CollectionVariablesEditorProps {
  collection: Collection;
  dirty: boolean;
  onChange: (next: Collection) => void;
  onSave: () => Promise<void>;
  onDiscard: () => void;
}

/** A collection's shared variables and shared headers, edited on the Variables page. */
export function CollectionVariablesEditor({
  collection,
  dirty,
  onChange,
  onSave,
  onDiscard,
}: CollectionVariablesEditorProps) {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-[16px] font-extrabold text-ink">Variables</h2>

        <div className="flex items-center gap-2">
          {dirty && (
            <>
              <span className="rounded bg-warn-soft px-2 py-0.5 text-[11px] font-semibold text-warn-ink">
                Unsaved changes
              </span>
              <button
                type="button"
                onClick={onDiscard}
                className={btn.secondarySm}
              >
                Discard
              </button>
            </>
          )}
          <button
            type="button"
            disabled={!dirty}
            onClick={() => {
              void onSave().catch(() => undefined);
            }}
            className={btn.primarySm}
          >
            <Save className="h-3.5 w-3.5" />
            Save
          </button>
        </div>
      </div>

      <section className="-mt-3 flex flex-col gap-2.5">
        <KeyValueTable
          rows={collection.variables}
          onChange={(variables) => {
            onChange({ ...collection, variables });
          }}
          keyPlaceholder="Variable name"
          valuePlaceholder="Value"
          allowSecretToggle
          emptyLabel="No variables yet. Add one and use it as {{name}} in any request of this collection."
        />
        <p className="text-[12px] text-subtle">
          Mark a value secret to keep it in the OS keychain instead of the
          database.
        </p>
      </section>

      <section className="flex flex-col gap-2.5">
        <div>
          <h2 className="text-[16px] font-extrabold text-ink">
            Shared headers
          </h2>
          <p className="mt-0.5 text-[12.5px] text-muted">
            Sent with every request in this collection, unless the request sets
            the same header itself.
          </p>
        </div>
        <KeyValueTable
          rows={collection.sharedHeaders}
          onChange={(sharedHeaders) => {
            onChange({ ...collection, sharedHeaders });
          }}
          keyPlaceholder="Header"
          valuePlaceholder="Value"
          allowSecretToggle
          emptyLabel="No shared headers"
        />
      </section>

      <p className="text-[12px] text-subtle">
        The collection&apos;s name, Schematica sync mode and shared sign-in are
        under its ⋯ menu in the sidebar → Collection settings.
      </p>
    </div>
  );
}

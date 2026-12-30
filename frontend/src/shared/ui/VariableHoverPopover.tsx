import { Input } from './Input';

export interface EditingVarState {
  name: string;
  value: string;
  scope: 'environment' | 'collection' | 'global';
}

export interface VariableLookupInfo {
  defined: boolean;
  value: string;
  rawValue: string;
  isSecret: boolean;
  scope: 'environment' | 'collection' | 'global';
}

const SCOPE_HINT = {
  environment: 'Only while this environment is the selected one.',
  collection: 'For every request in this collection.',
  global: 'For every request, in every environment.',
} as const;

interface VariableHoverPopoverProps {
  /** True when the request is in a collection, so "collection" can be chosen as the place to save. */
  hasCollection: boolean;
  templateVars: string[];
  editingVar: EditingVarState | null;
  savingVar: boolean;
  lookupVar: (name: string) => VariableLookupInfo;
  onSelectVar: (next: EditingVarState | null) => void;
  onSave: () => void;
}

/** Hover/click popover allowing inline editing of `{{variables}}` from an input field. */
export function VariableHoverPopover({
  hasCollection,
  templateVars,
  editingVar,
  savingVar,
  lookupVar,
  onSelectVar,
  onSave,
}: VariableHoverPopoverProps) {
  return (
    <div
      className="absolute top-full left-0 z-40 max-w-[calc(100vw-2rem)] pt-1"
      onMouseDown={(e) => {
        e.stopPropagation();
      }}
    >
      <div className="flex flex-wrap items-center gap-1.5 rounded-xl border border-line-strong bg-surface px-2.5 py-2 shadow-popover">
        {templateVars.map((name) => {
          const info = lookupVar(name);
          const active = editingVar?.name === name;
          return (
            <button
              key={name}
              type="button"
              onClick={() => {
                onSelectVar({
                  name,
                  value: info.isSecret ? '' : info.rawValue,
                  scope: info.scope,
                });
              }}
              className={`inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 font-mono text-[11.5px] font-semibold transition-colors ${
                active
                  ? 'bg-accent text-on-accent'
                  : info.defined
                    ? 'bg-accent-soft text-accent-ink hover:bg-accent hover:text-on-accent'
                    : 'bg-warn-soft text-warn-ink underline decoration-wavy underline-offset-2'
              }`}
            >
              <span>{`{{${name}}}`}</span>
              <span className="max-w-[120px] truncate font-sans text-[10.5px] font-medium opacity-85">
                {info.defined ? info.value || '(empty)' : 'undefined'}
              </span>
            </button>
          );
        })}

        {editingVar && (
          <div className="mt-1 flex w-full min-w-[260px] flex-col gap-2 border-t border-line pt-2">
            <div className="flex items-center gap-1.5 text-[11px] font-semibold text-muted">
              <span className="font-mono text-ink">
                {`{{${editingVar.name}}}`}
              </span>
              <div className="ml-auto flex gap-1">
                {(hasCollection
                  ? (['environment', 'collection', 'global'] as const)
                  : (['environment', 'global'] as const)
                ).map((scope) => (
                  <button
                    key={scope}
                    type="button"
                    onClick={() => {
                      onSelectVar({ ...editingVar, scope });
                    }}
                    className={`rounded px-1.5 py-0.5 text-[10.5px] capitalize ${
                      editingVar.scope === scope
                        ? 'bg-accent-soft text-accent-ink'
                        : 'bg-sunken text-muted hover:text-ink'
                    }`}
                  >
                    {scope}
                  </button>
                ))}
              </div>
            </div>
            <p className="text-[11px] text-subtle">
              {SCOPE_HINT[editingVar.scope]}
            </p>
            <Input
              variant="bare"
              type="text"
              autoFocus
              value={editingVar.value}
              placeholder={
                lookupVar(editingVar.name).isSecret
                  ? 'Enter new secret value...'
                  : 'Enter value...'
              }
              onChange={(e) => {
                onSelectVar({ ...editingVar, value: e.target.value });
              }}
              onKeyDown={(e) => {
                if (e.key === 'Escape') {
                  e.preventDefault();
                  e.stopPropagation();
                  onSelectVar(null);
                } else if (e.key === 'Enter') {
                  e.preventDefault();
                  e.stopPropagation();
                  onSave();
                }
              }}
              className="h-8 rounded-md bg-sunken px-2.5 font-mono text-[12px] text-ink outline-none focus:ring-2 focus:ring-accent/50"
            />
            <div className="flex justify-end gap-1.5">
              <button
                type="button"
                onClick={() => {
                  onSelectVar(null);
                }}
                className="h-7 rounded-md border border-line-strong px-2.5 text-[11.5px] font-semibold text-muted hover:bg-sunken hover:text-ink"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={
                  savingVar ||
                  (lookupVar(editingVar.name).isSecret &&
                    editingVar.value.trim() === '')
                }
                onClick={onSave}
                className="h-7 rounded-md bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-3 text-[11.5px] font-bold text-white hover:brightness-110 disabled:opacity-50"
              >
                Save
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

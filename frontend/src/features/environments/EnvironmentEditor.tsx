import { useState, useEffect } from 'react';
import { Plus, Save, Trash2, Upload, Download, KeyRound } from 'lucide-react';

import type { Environment } from '@/shared/types/domain';
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';

import {
  parseDotEnv,
  mergeDotEnv,
  REVEAL_TIMEOUT_MS,
  splitKeychainRows,
  replaceKeychainRow,
} from './envLogic';

interface EnvironmentEditorProps {
  env: Environment;
  dirty: boolean;
  isActive: boolean;
  canDelete: boolean;
  onChange: (env: Environment) => void;
  onSetActive: () => void;
  onSave: () => Promise<void>;
  onDelete: () => Promise<void>;
  onExportDotEnv: () => Promise<void>;
  onRevealSecret: (key: string) => Promise<string | null>;
}

interface Revealed {
  key: string;
  value: string;
}

const BUTTON =
  'inline-flex items-center gap-1 rounded border border-line px-2.5 py-1 text-xs text-muted hover:bg-sunken focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none';

/**
 * Editor for one environment. Its draft lives in the parent (store) so it is
 * not lost on navigation; only transient UI state (import box, reveal timer)
 * is local and is reset when the selected environment changes.
 */
export function EnvironmentEditor({
  env,
  dirty,
  isActive,
  canDelete,
  onChange,
  onSetActive,
  onSave,
  onDelete,
  onExportDotEnv,
  onRevealSecret,
}: EnvironmentEditorProps) {
  const [dotEnvInput, setDotEnvInput] = useState('');
  const [showImport, setShowImport] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [revealed, setRevealed] = useState<Revealed | null>(null);

  const { keychain, editable } = splitKeychainRows(env.variables);

  useEffect(() => {
    if (!revealed) return;

    const hide = () => {
      setRevealed(null);
    };
    const timer = window.setTimeout(hide, REVEAL_TIMEOUT_MS);

    window.addEventListener('blur', hide);

    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('blur', hide);
    };
  }, [revealed]);

  const applyDotEnv = () => {
    const pairs = parseDotEnv(dotEnvInput);

    if (pairs.length === 0) return;

    onChange({
      ...env,
      variables: mergeDotEnv(
        env.variables,
        pairs,
        () => `kv-${crypto.randomUUID()}`,
      ),
    });
    setDotEnvInput('');
    setShowImport(false);
  };

  const reveal = async (key: string) => {
    const value = await onRevealSecret(key);

    setRevealed(value === null ? null : { key, value });
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <input
            type="text"
            aria-label="Environment name"
            value={env.name}
            onChange={(e) => {
              onChange({ ...env, name: e.target.value });
            }}
            className="rounded border border-line bg-canvas px-2.5 py-1 text-sm font-semibold text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
          />

          <label className="flex items-center gap-1.5 text-xs text-muted">
            <input
              type="checkbox"
              checked={Boolean(env.isGlobal)}
              onChange={(e) => {
                onChange({ ...env, isGlobal: e.target.checked });
              }}
              className="accent-accent"
            />
            Global Scope
          </label>

          {dirty && (
            <span className="rounded bg-warn-soft px-2 py-0.5 text-[10px] font-medium text-warn-ink">
              Unsaved changes
            </span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-1.5">
          {!env.isGlobal && !isActive && (
            <button type="button" onClick={onSetActive} className={BUTTON}>
              Set Active
            </button>
          )}

          <button
            type="button"
            aria-expanded={showImport}
            onClick={() => {
              setShowImport((v) => !v);
            }}
            className={BUTTON}
          >
            <Upload className="h-3.5 w-3.5" />
            Import .env
          </button>

          <button
            type="button"
            onClick={() => {
              void onExportDotEnv();
            }}
            className={BUTTON}
          >
            <Download className="h-3.5 w-3.5" />
            Export .env
          </button>

          <button
            type="button"
            onClick={() => {
              void onSave().catch(() => undefined);
            }}
            className="inline-flex items-center gap-1 rounded bg-accent px-3 py-1 text-xs font-semibold text-white hover:opacity-90 focus-visible:ring-2 focus-visible:ring-accent focus-visible:ring-offset-1 focus-visible:outline-none"
          >
            <Save className="h-3.5 w-3.5" />
            Save
          </button>

          {canDelete && (
            <button
              type="button"
              aria-label="Delete Environment"
              onClick={() => {
                setConfirmDelete(true);
              }}
              className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-danger/45 px-2.5 text-[12px] font-semibold text-danger-ink transition-colors hover:bg-danger-soft focus-visible:outline-none"
            >
              <Trash2 className="h-3.5 w-3.5" />
              <span>Delete</span>
            </button>
          )}
        </div>
      </div>

      {showImport && (
        <div className="flex flex-col gap-2 rounded-md border border-line bg-canvas p-3">
          <textarea
            rows={4}
            aria-label=".env contents"
            value={dotEnvInput}
            onChange={(e) => {
              setDotEnvInput(e.target.value);
            }}
            placeholder="BASE_URL=https://api.staging.internal&#10;API_SECRET=..."
            className="w-full rounded border border-line bg-surface p-2 font-mono text-xs text-ink focus-visible:ring-1 focus-visible:ring-accent focus-visible:outline-none"
          />

          <p className="text-[11px] text-subtle">
            Variables are merged into the draft below; nothing is saved until
            you press Save.
          </p>

          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => {
                setShowImport(false);
              }}
              className={BUTTON}
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={applyDotEnv}
              className="rounded bg-accent px-3 py-1 text-xs font-semibold text-white"
            >
              Apply .env
            </button>
          </div>
        </div>
      )}

      <p className="px-1 text-[11px] text-subtle">
        Tip: a value can reference an external secret manager and is resolved at
        send time (never stored): <code>vault://secret/app/db#password</code>{' '}
        (uses VAULT_ADDR / VAULT_TOKEN), <code>op://Vault/Item/field</code>{' '}
        (1Password CLI), or <code>awssm://prod/db-creds#password</code> (AWS
        Secrets Manager).
      </p>

      {keychain.length > 0 && (
        <ul className="flex flex-col gap-1.5">
          {keychain.map((row) => (
            <li
              key={row.id}
              className="flex flex-wrap items-center gap-2 rounded-md border border-line bg-canvas px-3 py-1.5 text-xs"
            >
              <KeyRound className="h-3.5 w-3.5 text-warn-ink" aria-hidden />
              <span className="font-mono text-ink">{row.key}</span>
              <span className="text-subtle">Stored in OS Keychain</span>

              <span className="ml-auto flex items-center gap-1.5">
                {revealed?.key === row.key && (
                  <span
                    role="status"
                    className="rounded bg-surface px-2 py-0.5 font-mono text-[11px] text-ok-ink"
                  >
                    {revealed.value}
                  </span>
                )}
                <button
                  type="button"
                  onClick={() => {
                    if (revealed?.key === row.key) {
                      setRevealed(null);

                      return;
                    }

                    void reveal(row.key);
                  }}
                  className={BUTTON}
                >
                  {revealed?.key === row.key ? 'Hide' : 'Reveal'}
                </button>
                <button
                  type="button"
                  aria-label={`Replace stored value of ${row.key}`}
                  onClick={() => {
                    onChange({
                      ...env,
                      variables: replaceKeychainRow(env.variables, row.id),
                    });
                  }}
                  className={BUTTON}
                >
                  Replace
                </button>
                <button
                  type="button"
                  aria-label={`Remove ${row.key}`}
                  onClick={() => {
                    onChange({
                      ...env,
                      variables: env.variables.filter((v) => v.id !== row.id),
                    });
                  }}
                  className={BUTTON}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </span>
            </li>
          ))}
        </ul>
      )}

      <KeyValueTable
        rows={editable}
        onChange={(rows) => {
          onChange({ ...env, variables: [...keychain, ...rows] });
        }}
        keyPlaceholder="Variable Name"
        valuePlaceholder="Value"
        allowSecretToggle
        emptyLabel="No variables defined in this environment"
      />

      <p className="flex items-center gap-1 text-[11px] text-subtle">
        <Plus className="h-3 w-3" aria-hidden />
        Secrets are written to the OS Keychain when you save.
      </p>

      <ConfirmDialog
        open={confirmDelete}
        title={`Delete "${env.name}"?`}
        description="This permanently removes this environment and its variables from your workspace."
        tone="danger"
        confirmLabel="Delete environment"
        onConfirm={() => {
          setConfirmDelete(false);
          void onDelete();
        }}
        onCancel={() => {
          setConfirmDelete(false);
        }}
      />
    </div>
  );
}

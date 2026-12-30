import { useState } from 'react';

import { newId } from '@/shared/lib/ids';
import { errorMessage } from '@/shared/lib/errors';
import { ModalDialog } from '@/shared/ui/ModalDialog';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

interface SetVariableDialogProps {
  /** Suggested variable name (may be empty). */
  initialName: string;
  value: string;
  onClose: () => void;
}

const GLOBALS_NEW = '__new_globals__';

const NAME_RE = /^[A-Za-z_][\w.-]*$/;

/** A variable name suggested by a JSON key or path segment, or '' when none fits. */
export function suggestVariableName(label: string | undefined): string {
  const cleaned = (label ?? '')
    .replace(/[^\w.-]+/g, '_')
    .replace(/^_+|_+$/g, '');

  return NAME_RE.test(cleaned) ? cleaned : '';
}

/**
 * Saves text taken from a response as a variable of an environment, replacing the
 * variable of the same name when there is one.
 */
export function SetVariableDialog({
  initialName,
  value,
  onClose,
}: SetVariableDialogProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  // The Globals are always offered; they are created the first time something is saved to them.
  const stored = snapshot?.environments ?? [];
  const environments = stored.some((e) => e.isGlobal)
    ? stored
    : [
        ...stored,
        {
          id: GLOBALS_NEW,
          name: 'Globals',
          isGlobal: true,
          variables: [],
          updatedAt: '',
        },
      ];
  const [envId, setEnvId] = useState(
    environments.some((e) => e.id === activeEnvId && !e.isGlobal)
      ? activeEnvId
      : (environments.find((e) => !e.isGlobal)?.id ??
          environments[0]?.id ??
          ''),
  );
  const [name, setName] = useState(initialName);
  const [secret, setSecret] = useState(false);
  const [busy, setBusy] = useState(false);

  const env = environments.find((e) => e.id === envId);
  const nameOk = NAME_RE.test(name.trim());
  const replaces = env?.variables.some((v) => v.key === name.trim()) ?? false;

  const save = async () => {
    if (!transport || !env || !nameOk || busy) return;

    setBusy(true);
    try {
      const key = name.trim();
      const row = {
        id: newId('kv'),
        key,
        value,
        enabled: true,
        isSecret: secret,
      };
      const variables = replaces
        ? env.variables.map((v) =>
            v.key === key
              ? { ...v, value, enabled: true, isSecret: secret }
              : v,
          )
        : [...env.variables, row];

      await transport.saveEnvironment({
        ...env,
        id: env.id === GLOBALS_NEW ? '' : env.id,
        variables,
      });
      await refreshSnapshot();
      showToast(`Set {{${key}}} in ${env.name}`, 'success');
      onClose();
    } catch (err) {
      showToast(errorMessage(err, 'Could not save the variable'), 'error');
      setBusy(false);
    }
  };

  const preview = value.length > 300 ? `${value.slice(0, 300)}…` : value;

  return (
    <ModalDialog
      label="Set as environment variable"
      onClose={onClose}
      className="max-w-md"
    >
      <div className="flex flex-col gap-5 p-6">
        <div>
          <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
            Set as environment variable
          </h2>
          <p className="mt-1 text-[13px] text-muted">
            Use it in any request as{' '}
            <code className="font-mono text-ink">{`{{${name.trim() || 'name'}}}`}</code>
            .
          </p>
        </div>

        {environments.length === 0 ? (
          <p className="text-[13px] text-muted">
            There is no environment yet. Create one under Environments first.
          </p>
        ) : (
          <>
            <label className="flex flex-col gap-1.5">
              <span className="text-[12.5px] font-semibold text-muted">
                Variable name
              </span>
              <input
                type="text"
                autoFocus
                value={name}
                placeholder="e.g. authToken"
                onChange={(e) => {
                  setName(e.target.value);
                }}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    void save();
                  }
                }}
                className="h-9 rounded-lg border border-transparent bg-sunken px-3 font-mono text-[13px] text-ink outline-none focus:border-accent/60"
              />
              {name.trim() !== '' && !nameOk && (
                <span className="text-[12px] text-danger-ink">
                  Use letters, digits, “_”, “.” or “-”, starting with a letter
                  or “_”.
                </span>
              )}
            </label>

            <div className="flex flex-col gap-1.5">
              <span className="text-[12.5px] font-semibold text-muted">
                Save to
              </span>
              <CustomSelect
                ariaLabel="Environment"
                value={envId}
                options={environments.map((e) => ({
                  value: e.id,
                  label: e.isGlobal ? 'Globals (every environment)' : e.name,
                }))}
                onChange={setEnvId}
                menuMinWidth="260px"
              />
              {replaces && (
                <span className="text-[12px] text-warn-ink">
                  This replaces the existing value of {`{{${name.trim()}}}`}.
                </span>
              )}
            </div>

            <div className="flex flex-col gap-1.5">
              <span className="text-[12.5px] font-semibold text-muted">
                Value
              </span>
              <pre className="max-h-32 overflow-auto rounded-lg bg-sunken px-3 py-2 font-mono text-[12.5px] break-all whitespace-pre-wrap text-ink">
                {preview}
              </pre>
            </div>

            <label className="flex items-center gap-2.5 text-[13px] text-ink">
              <input
                type="checkbox"
                checked={secret}
                onChange={(e) => {
                  setSecret(e.target.checked);
                }}
                className="accent-accent"
              />
              Keep the value secret (stored in the keychain)
            </label>
          </>
        )}

        <div className="flex justify-end gap-2.5">
          <button
            type="button"
            onClick={onClose}
            className="h-9 rounded-[9px] border border-line-strong px-4 text-[13px] font-bold text-ink hover:bg-sunken"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={!env || !nameOk || busy}
            onClick={() => {
              void save();
            }}
            className="h-9 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white hover:brightness-110 disabled:opacity-50"
          >
            Set variable
          </button>
        </div>
      </div>
    </ModalDialog>
  );
}

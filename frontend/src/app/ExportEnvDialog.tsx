import { Copy, Download } from 'lucide-react';
import { useRef, useState, useEffect } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  type EnvExportFormat,
  formatEnvironmentsExport,
} from '@/shared/lib/envExport';

const FORMAT_OPTIONS: ReadonlyArray<{ value: EnvExportFormat; label: string }> =
  [
    { value: 'tapa-json', label: 'TAPA (.json)' },
    { value: 'postman', label: 'Postman Environment (.json)' },
    { value: 'dotenv', label: '.env' },
  ];

/**
 * Environment export dialog opened via `tapa:export-env`, the top bar env
 * menu, `Ctrl+Shift+X`, or the Command Palette. Secret values are excluded by
 * default and replaced with a redaction marker unless explicitly opted in.
 */
export function ExportEnvDialog() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [open, setOpen] = useState(false);
  const [scope, setScope] = useState<string>('current');
  const [format, setFormat] = useState<EnvExportFormat>('tapa-json');
  const [includeSecrets, setIncludeSecrets] = useState(false);
  const [busy, setBusy] = useState(false);
  const cancelRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const onOpen = (e: Event) => {
      const detail = (e as CustomEvent<{ envId?: string } | null>).detail;
      setScope(detail?.envId ?? 'current');
      setIncludeSecrets(false);
      setOpen(true);
    };
    window.addEventListener('tapa:export-env', onOpen);
    return () => {
      window.removeEventListener('tapa:export-env', onOpen);
    };
  }, []);

  useEffect(() => {
    if (!open) return;
    cancelRef.current?.focus();

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
      }
    };
    // Bubble phase so CustomSelect's capture-phase Escape closes just the dropdown first.
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  if (!open || !snapshot) return null;

  const envs = snapshot.environments;
  const scopeOptions = [
    { value: 'current', label: 'Current active environment' },
    { value: 'all', label: `All environments (${String(envs.length)})` },
    ...envs.map((e) => ({ value: e.id, label: e.name })),
  ];

  const resolveTargets = () => {
    if (scope === 'all') return envs;
    if (scope === 'current') {
      const active = envs.find((e) => e.id === activeEnvId) ?? envs[0];
      return active ? [active] : [];
    }
    const one = envs.find((e) => e.id === scope);
    return one ? [one] : [];
  };

  const buildOutput = async () => {
    const targets = resolveTargets();
    const secretsMap = new Map<string, string>();

    if (includeSecrets) {
      if (!transport) {
        throw new Error('Cannot read secrets: transport is unavailable.');
      }

      const missing: string[] = [];
      for (const env of targets) {
        for (const v of env.variables) {
          if (v.isSecret && v.key.trim() !== '') {
            try {
              const real = await transport.revealEnvironmentSecret(
                env.id,
                v.key,
              );
              if (!real) {
                missing.push(`${env.name}.${v.key}`);
              } else {
                secretsMap.set(`${env.id}:${v.key}`, real);
              }
            } catch {
              missing.push(`${env.name}.${v.key}`);
            }
          }
        }
      }

      if (missing.length > 0) {
        throw new Error(
          `Could not read secret(s) from the keychain: ${missing.join(', ')}`,
        );
      }
    }

    return formatEnvironmentsExport(targets, format, includeSecrets, (id, k) =>
      secretsMap.get(`${id}:${k}`),
    );
  };

  const handleDownload = async () => {
    if (!transport) return;
    setBusy(true);
    try {
      const out = await buildOutput();
      const savedPath = await transport.saveTextFile(out.filename, out.content);
      if (savedPath) {
        showToast(`Saved ${savedPath}`, 'success');
        setOpen(false);
      }
    } catch (err) {
      showToast(errorMessage(err, 'Failed to export environments'), 'error');
    } finally {
      setBusy(false);
    }
  };

  const handleCopy = async () => {
    setBusy(true);
    try {
      const out = await buildOutput();
      const ok = await copyTextToClipboard(out.content);
      showToast(
        ok ? 'Copied exported environments' : 'Could not copy to clipboard',
        ok ? 'success' : 'error',
      );
      if (ok) setOpen(false);
    } catch (err) {
      showToast(errorMessage(err, 'Failed to export environments'), 'error');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Export environments"
      onClick={() => {
        setOpen(false);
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
          Export environments
        </h2>
        <p className="mt-1 text-[13px] text-muted">
          Secrets are replaced with a redaction marker unless you explicitly
          include them below.
        </p>

        <div className="mt-5 flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <span className="text-[12px] font-semibold text-muted">
              Which environments
            </span>
            <CustomSelect
              ariaLabel="Environments to export"
              value={scope}
              options={scopeOptions}
              onChange={setScope}
              menuMinWidth="260px"
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <span className="text-[12px] font-semibold text-muted">Format</span>
            <CustomSelect<EnvExportFormat>
              ariaLabel="Export format"
              value={format}
              options={FORMAT_OPTIONS}
              onChange={setFormat}
              menuMinWidth="240px"
            />
          </div>

          <label className="flex cursor-pointer items-start gap-2.5 pt-1">
            <input
              type="checkbox"
              checked={includeSecrets}
              onChange={(e) => {
                setIncludeSecrets(e.target.checked);
              }}
              className="mt-0.5 h-4 w-4 accent-accent"
            />
            <div>
              <b className="block text-[13px] text-ink">
                Include secret values
              </b>
              <span className="block text-[12px] text-muted">
                Off by default. Leave unchecked when sharing files.
              </span>
            </div>
          </label>

          {includeSecrets && (
            <div className="rounded-md border-l-[3px] border-warn bg-warn-soft px-3 py-2 text-[12.5px] text-warn-ink">
              Warning: secret values will be written in plain text. Only share
              this file through a secure channel.
            </div>
          )}
        </div>

        <div className="mt-6 flex items-center justify-end gap-2">
          <button
            ref={cancelRef}
            type="button"
            onClick={() => {
              setOpen(false);
            }}
            className="h-9 rounded-[9px] border border-line-strong px-3.5 text-[13px] font-bold text-ink hover:bg-sunken"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              void handleCopy();
            }}
            className="inline-flex h-9 items-center gap-1.5 rounded-[9px] border border-line-strong px-3.5 text-[13px] font-semibold text-ink hover:bg-sunken disabled:opacity-50"
          >
            <Copy className="h-3.5 w-3.5" />
            Copy
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              void handleDownload();
            }}
            className="inline-flex h-9 items-center gap-1.5 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white hover:brightness-110 disabled:opacity-50"
          >
            <Download className="h-3.5 w-3.5" />
            Export
          </button>
        </div>
      </div>
    </div>
  );
}

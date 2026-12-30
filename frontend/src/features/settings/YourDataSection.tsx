import { Application } from '@wailsio/runtime';
import { useRef, useState, type ReactNode } from 'react';

import { btn } from '@/shared/ui/buttonStyles';
import { errorMessage } from '@/shared/lib/errors';
import { ModalDialog } from '@/shared/ui/ModalDialog';
import { ConfirmDialog } from '@/shared/ui/ConfirmDialog';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

interface CardProps {
  title: string;
  children: ReactNode;
  actions: ReactNode;
}

function Card({ title, children, actions }: CardProps) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-b border-line py-4 last:border-b-0">
      <div className="min-w-0 flex-1 basis-[320px]">
        <h3 className="text-[13.5px] font-semibold text-ink">{title}</h3>
        <p className="mt-0.5 max-w-[560px] text-[12.5px] leading-relaxed text-muted">
          {children}
        </p>
      </div>
      <div className="flex shrink-0 flex-wrap items-center gap-2">
        {actions}
      </div>
    </div>
  );
}

const today = () => new Date().toISOString().slice(0, 10);

/**
 * Settings → Storage → Your data: export, back up and restore everything in a workspace, and
 * take the secrets along, which none of the exports contain.
 */
export function YourDataSection({ sqlite }: { sqlite: boolean }) {
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const fileRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [pendingImport, setPendingImport] = useState<File | null>(null);
  const [confirmSecrets, setConfirmSecrets] = useState(false);
  const [restartNeeded, setRestartNeeded] = useState(false);

  const run = async (failure: string, work: () => Promise<void>) => {
    if (!transport || busy) return;

    setBusy(true);
    try {
      await work();
    } catch (err) {
      showToast(errorMessage(err, failure), 'error');
    } finally {
      setBusy(false);
    }
  };

  const exportWorkspace = () =>
    run('Could not export the workspace', async () => {
      const raw = await transport?.exportTapaArchive();
      if (raw === undefined) return;

      const path = await transport?.saveTextFile(
        `tapa-workspace-${today()}.tapa`,
        raw,
      );
      if (path) showToast(`Exported to ${path}`, 'success');
    });

  const importWorkspace = (file: File) =>
    run('Could not restore that file', async () => {
      const raw = await file.text();
      await transport?.importTapaArchive(raw);
      await refreshSnapshot();
      showToast(`Restored “${file.name}”`, 'success');
    });

  const backUp = () =>
    run('Could not back up the database', async () => {
      const path = await transport?.exportDatabaseBackup();
      if (path) showToast(`Backed up to ${path}`, 'success');
    });

  const restoreBackup = () =>
    run('Could not restore that backup', async () => {
      const outcome = await transport?.restoreDatabaseBackup();
      if (outcome?.staged) setRestartNeeded(true);
    });

  const exportSecrets = () =>
    run('Could not export the secrets', async () => {
      const out = await transport?.exportSecretsToFile();
      if (!out?.path) return;

      showToast(
        out.missing > 0
          ? `Saved ${String(out.count)} secrets to ${out.path}. ${String(out.missing)} were missing from the keychain and are listed in the file.`
          : `Saved ${String(out.count)} secrets to ${out.path}`,
        out.missing > 0 ? 'info' : 'success',
      );
    });

  return (
    <section className="flex flex-col py-2">
      <Card
        title="Export your workspace"
        actions={
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              void exportWorkspace();
            }}
            className={btn.secondary}
          >
            Export workspace…
          </button>
        }
      >
        Collections, folders, requests, saved examples, environments and
        variables in one portable{' '}
        <code className="font-mono text-ink">.tapa</code> file, to move to
        another machine or share. Request history, settings and secrets are not
        included.
      </Card>

      <Card
        title="Restore a workspace export"
        actions={
          <>
            <button
              type="button"
              disabled={busy}
              onClick={() => {
                fileRef.current?.click();
              }}
              className={btn.secondary}
            >
              Choose .tapa file…
            </button>
            <input
              ref={fileRef}
              type="file"
              accept=".tapa,.json,application/json"
              hidden
              data-testid="restore-tapa-input"
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = '';
                if (file) setPendingImport(file);
              }}
            />
          </>
        }
      >
        Bring a <code className="font-mono text-ink">.tapa</code> export back.
        Anything in it replaces the items here that have the same id; everything
        else is kept.
      </Card>

      <Card
        title="Back up everything"
        actions={
          <>
            <button
              type="button"
              disabled={busy || !sqlite}
              onClick={() => {
                void backUp();
              }}
              className={btn.secondary}
            >
              Back up now
            </button>
            <button
              type="button"
              onClick={() => {
                void transport?.openDataFolder().catch((err: unknown) => {
                  showToast(
                    errorMessage(err, 'Could not open the folder'),
                    'error',
                  );
                });
              }}
              className={btn.ghost}
            >
              Open data folder
            </button>
          </>
        }
      >
        {sqlite
          ? 'A complete copy of the database, including request history and settings, saved in the backups folder next to your data (the newest ten are kept).'
          : 'Backups of a PostgreSQL workspace are made with pg_dump. Your local settings database is separate.'}
      </Card>

      <Card
        title="Restore from a backup"
        actions={
          <button
            type="button"
            disabled={busy || !sqlite}
            onClick={() => {
              void restoreBackup();
            }}
            className={btn.secondary}
          >
            Choose backup…
          </button>
        }
      >
        Replace this workspace&apos;s data with a backup made by TAPA. TAPA
        checks the file first and applies it when it restarts; the data it
        replaces is kept as a backup of its own, so nothing is lost. Secrets are
        not in a backup: on the same computer they are still in the keychain, on
        another one they have to be entered again.
      </Card>

      <Card
        title="Your secrets"
        actions={
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              setConfirmSecrets(true);
            }}
            className={btn.secondary}
          >
            Export secrets…
          </button>
        }
      >
        Passwords and tokens marked secret live in your system keychain, so none
        of the exports above contain them. To take them with you, export them
        here, or export one environment as{' '}
        <code className="font-mono text-ink">.env</code> with “Include secret
        values”. The secrets file is plain text: keep it safe and delete it
        afterwards.
      </Card>

      <ConfirmDialog
        open={pendingImport !== null}
        title={`Restore “${pendingImport?.name ?? ''}”?`}
        description="Items in this file replace the collections, requests and environments here that share their ids. Your other data is kept."
        confirmLabel="Restore"
        onConfirm={() => {
          const file = pendingImport;
          setPendingImport(null);
          if (file) void importWorkspace(file);
        }}
        onCancel={() => {
          setPendingImport(null);
        }}
      />

      <ConfirmDialog
        open={confirmSecrets}
        title="Save your secrets as plain text?"
        description="The file lists every password and token TAPA keeps in the keychain, readable by anyone who finds it. Save it somewhere private, and delete it once the secrets are in your password manager or on the other machine."
        tone="danger"
        confirmLabel="Choose where to save"
        onConfirm={() => {
          setConfirmSecrets(false);
          void exportSecrets();
        }}
        onCancel={() => {
          setConfirmSecrets(false);
        }}
      />

      {restartNeeded && (
        <ModalDialog
          label="Restart to finish restoring"
          onClose={() => {
            setRestartNeeded(false);
          }}
          className="max-w-md"
        >
          <div className="flex flex-col gap-4 p-6">
            <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
              Restart TAPA to finish restoring
            </h2>
            <p className="text-[13px] leading-relaxed text-muted">
              The backup is checked and ready. It replaces your data the next
              time TAPA starts, and what it replaces is kept in the backups
              folder. Close TAPA now, then open it again.
            </p>
            <div className="flex justify-end gap-2.5">
              <button
                type="button"
                onClick={() => {
                  setRestartNeeded(false);
                }}
                className={btn.secondary}
              >
                Later
              </button>
              <button
                type="button"
                autoFocus
                onClick={() => {
                  void Application.Quit().catch(() => undefined);
                }}
                className={btn.primary}
              >
                Quit TAPA now
              </button>
            </div>
          </div>
        </ModalDialog>
      )}
    </section>
  );
}

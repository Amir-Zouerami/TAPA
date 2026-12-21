import { Plus } from 'lucide-react';

import type { Environment } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { errorMessage } from './envLogic';
import { useEnvDraftStore } from './useEnvDraftStore';
import { EnvironmentEditor } from './EnvironmentEditor';

/**
 * Environment & Variable Manager supporting Global vs Named environments,
 * drafts that persist across navigation, OS Keychain-backed secrets, and
 * .env import/export.
 */
export function EnvironmentsView() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const setActiveEnvId = useWorkspaceStore((s) => s.setActiveEnvId);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const drafts = useEnvDraftStore((s) => s.drafts);
  const selectedId = useEnvDraftStore((s) => s.selectedId);
  const select = useEnvDraftStore((s) => s.select);
  const setDraft = useEnvDraftStore((s) => s.setDraft);
  const clearDraft = useEnvDraftStore((s) => s.clearDraft);

  if (!snapshot) return null;

  const persisted: Environment | undefined =
    snapshot.environments.find((e) => e.id === selectedId) ??
    snapshot.environments.find((e) => e.id === activeEnvId) ??
    snapshot.environments[0];

  const draft = persisted ? drafts[persisted.id] : undefined;
  const currentEnv = draft ?? persisted;

  const handleCreateEnv = async () => {
    if (!transport) return;

    try {
      const created = await transport.saveEnvironment({
        id: '',
        name: `Env ${String(snapshot.environments.length + 1)}`,
        variables: [],
        updatedAt: new Date().toISOString(),
      });

      select(created.id);
      await refreshSnapshot();
      showToast(`Created environment "${created.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to create environment'), 'error');
    }
  };

  const handleSave = async (env: Environment) => {
    if (!transport) return;

    try {
      await transport.saveEnvironment(env);
      await refreshSnapshot();
      clearDraft(env.id);
      showToast('Environment saved (secrets stored in OS Keychain)', 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to save environment'), 'error');

      throw err;
    }
  };

  const handleDelete = async (env: Environment) => {
    if (!transport) return;

    try {
      await transport.deleteEnvironment(env.id);

      if (activeEnvId === env.id) setActiveEnvId('');

      clearDraft(env.id);
      await refreshSnapshot();
      showToast('Environment deleted', 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete environment'), 'error');
    }
  };

  const handleExport = (env: Environment) => {
    window.dispatchEvent(
      new CustomEvent('tapa:export-env', { detail: { envId: env.id } }),
    );
    return Promise.resolve();
  };

  const handleReveal = async (env: Environment, key: string) => {
    if (!transport) return null;

    try {
      const value = await transport.revealEnvironmentSecret(env.id, key);

      return value;
    } catch (err) {
      showToast(
        errorMessage(err, `Could not read "${key}" from the keychain`),
        'error',
      );

      return null;
    }
  };

  return (
    <div className="flex h-full min-h-0 bg-surface">
      {/* Left list of environments */}
      <aside className="flex w-[240px] shrink-0 flex-col border-r border-line bg-side px-3 py-4">
        <div className="flex items-center justify-between px-2">
          <span className="text-[10.5px] font-bold tracking-[0.09em] text-muted uppercase">
            Environments
          </span>
          <button
            type="button"
            title="New environment"
            aria-label="New Environment"
            onClick={() => {
              void handleCreateEnv();
            }}
            className="grid h-6 w-6 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
          >
            <Plus className="h-4 w-4" />
          </button>
        </div>

        <nav className="mt-3 flex flex-1 flex-col gap-0.5 overflow-y-auto">
          {snapshot.environments.map((env) => {
            const isSelected = persisted?.id === env.id;
            const isActive = activeEnvId === env.id;
            const isDirty = env.id in drafts;

            return (
              <button
                key={env.id}
                type="button"
                aria-pressed={isSelected}
                onClick={() => {
                  select(env.id);
                }}
                className={`flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors ${
                  isSelected
                    ? 'bg-sunken font-bold text-ink'
                    : 'font-medium text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                <span
                  className="h-2 w-2 shrink-0 rounded-full"
                  style={{
                    background: isActive ? 'var(--cl-ok)' : 'var(--cl-line-strong)',
                  }}
                />
                <span className="truncate">
                  {drafts[env.id]?.name ?? env.name}
                </span>

                {env.isGlobal && (
                  <span className="ml-auto rounded bg-info-soft px-1.5 py-0.5 text-[10px] font-semibold text-info-ink">
                    Global
                  </span>
                )}

                {isDirty && (
                  <span
                    className="ml-auto h-1.5 w-1.5 shrink-0 rounded-full bg-accent"
                    title="Unsaved changes"
                    role="img"
                    aria-label="Unsaved changes"
                  />
                )}
              </button>
            );
          })}
        </nav>
      </aside>

      {/* Right editor pane */}
      <div className="min-w-0 flex-1 overflow-y-auto px-8 py-6">
        <div className="mx-auto flex w-full max-w-[820px] flex-col gap-5">
          <div className="flex flex-wrap items-end justify-between gap-4">
            <div>
              <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
                Variables &amp; Secrets
              </span>
              <h1 className="mt-0.5 text-[26px] font-extrabold tracking-[-0.025em] text-ink">
                {currentEnv?.name ?? 'Environments'}
              </h1>
              <p className="mt-1 text-[13.5px] text-muted">
                Precedence: Local &gt; Environment &gt; Collection &gt; Global ·
                Secrets persist in OS Keychain.
              </p>
            </div>

            <button
              type="button"
              onClick={() => {
                void handleCreateEnv();
              }}
              className="inline-flex h-9 items-center gap-1.5 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-all hover:brightness-110"
            >
              <Plus className="h-3.5 w-3.5" />
              New environment
            </button>
          </div>

          <div className="h-px bg-line" />

          {currentEnv && (
            <EnvironmentEditor
              key={currentEnv.id}
              env={currentEnv}
              dirty={draft !== undefined}
              isActive={activeEnvId === currentEnv.id}
              canDelete={snapshot.environments.length > 1}
              onChange={setDraft}
              onSetActive={() => {
                setActiveEnvId(currentEnv.id);
                showToast(
                  `Switched active environment to "${currentEnv.name}"`,
                  'info',
                );
              }}
              onSave={() => handleSave(currentEnv)}
              onDelete={() => handleDelete(currentEnv)}
              onExportDotEnv={() => handleExport(currentEnv)}
              onRevealSecret={(key) => handleReveal(currentEnv, key)}
            />
          )}
        </div>
      </div>
    </div>
  );
}

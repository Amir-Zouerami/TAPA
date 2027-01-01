import { useState, useEffect } from 'react';
import { Plus, Globe, Boxes, Layers } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { NavItem } from '@/shared/ui/NavItem';
import { Button, ActionButton } from '@/shared/ui/Button';
import type { Collection, Environment } from '@/shared/types/domain';
import { useVariablesTarget } from '@/shared/stores/variablesTarget';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { errorMessage } from './envLogic';
import { ScopeHeader } from './ScopeHeader';
import { EnvironmentEditor } from './EnvironmentEditor';
import { CollectionVariablesEditor } from './CollectionVariablesEditor';
import { useEnvDraftStore, type VariableScopeRef } from './useEnvDraftStore';

/** Shown for the Globals until the first variable is saved; saving creates the real one. */
const GLOBALS_PLACEHOLDER: Environment = {
  id: '',
  name: 'Globals',
  isGlobal: true,
  variables: [],
  updatedAt: '',
};

const sameRef = (a: VariableScopeRef | null, b: VariableScopeRef) =>
  a !== null && a.kind === b.kind && a.id === b.id;

/** With more collections than this the rail gets a filter box, so a long list stays easy to search. */
const COLLECTION_FILTER_THRESHOLD = 8;

function RailHeading({
  icon,
  children,
  action,
}: {
  icon: React.ReactNode;
  children: React.ReactNode;
  action?: React.ReactNode;
}) {
  return (
    <div className="mt-5 mb-1.5 flex items-center justify-between px-2 first:mt-0">
      <span className="flex items-center gap-1.5 text-[10.5px] font-bold tracking-[0.09em] text-muted uppercase">
        {icon}
        {children}
      </span>
      {action}
    </div>
  );
}

interface RailRowProps {
  selected: boolean;
  label: string;
  detail?: string;
  dot?: 'active' | 'idle' | 'none';
  dirty?: boolean;
  onClick: () => void;
}

function RailRow({
  selected,
  label,
  detail,
  dot = 'none',
  dirty,
  onClick,
}: RailRowProps) {
  return (
    <NavItem
      aria-pressed={selected}
      onClick={onClick}
      className={`flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors ${
        selected
          ? 'bg-sunken font-bold text-ink'
          : 'font-medium text-muted hover:bg-sunken hover:text-ink'
      }`}
    >
      {dot !== 'none' && (
        <span
          className="h-2 w-2 shrink-0 rounded-full"
          style={{
            background:
              dot === 'active' ? 'var(--cl-ok)' : 'var(--cl-line-strong)',
          }}
        />
      )}
      <span className="min-w-0 flex-1 truncate" title={label}>
        {label}
      </span>
      {dirty && (
        <span
          className="h-1.5 w-1.5 shrink-0 rounded-full bg-accent"
          title="Unsaved changes"
          role="img"
          aria-label="Unsaved changes"
        />
      )}
      {detail && (
        <span className="shrink-0 text-[11px] font-medium text-subtle">
          {detail}
        </span>
      )}
    </NavItem>
  );
}

/**
 * The one place for every variable: Globals (everywhere), the named environments
 * (the server you are talking to) and each collection's shared variables and headers.
 * Each scope says in a sentence what it is and which value wins.
 */
export function EnvironmentsView() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const setActiveEnvId = useWorkspaceStore((s) => s.setActiveEnvId);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [collectionFilter, setCollectionFilter] = useState('');

  const drafts = useEnvDraftStore((s) => s.drafts);
  const collectionDrafts = useEnvDraftStore((s) => s.collectionDrafts);
  const selected = useEnvDraftStore((s) => s.selected);
  const select = useEnvDraftStore((s) => s.select);
  const setDraft = useEnvDraftStore((s) => s.setDraft);
  const clearDraft = useEnvDraftStore((s) => s.clearDraft);
  const setCollectionDraft = useEnvDraftStore((s) => s.setCollectionDraft);
  const clearCollectionDraft = useEnvDraftStore((s) => s.clearCollectionDraft);

  // Another part of the app asked for a particular scope (a collection's ⋯ menu, say).
  useEffect(() => {
    const target = useVariablesTarget.getState().take();
    if (target) select(target);
  }, [select]);

  if (!snapshot) return null;

  const needle = collectionFilter.trim().toLowerCase();
  const visibleCollections =
    needle === '' || snapshot.collections.length <= COLLECTION_FILTER_THRESHOLD
      ? snapshot.collections
      : snapshot.collections.filter((c) =>
          c.name.toLowerCase().includes(needle),
        );

  const globals = snapshot.environments.filter((e) => e.isGlobal);
  const globalRows = globals.length > 0 ? globals : [GLOBALS_PLACEHOLDER];
  const named = snapshot.environments.filter((e) => !e.isGlobal);

  // What is open: the user's pick if it still exists, otherwise the active environment.
  const pickedEnv =
    selected?.kind === 'env'
      ? [...globalRows, ...named].find((e) => e.id === selected.id)
      : undefined;
  const pickedCol =
    selected?.kind === 'collection'
      ? snapshot.collections.find((c) => c.id === selected.id)
      : undefined;
  const fallbackEnv =
    named.find((e) => e.id === activeEnvId) ?? named[0] ?? globalRows[0];
  const openEnv = pickedCol ? undefined : (pickedEnv ?? fallbackEnv);
  const openRef: VariableScopeRef | null = pickedCol
    ? { kind: 'collection', id: pickedCol.id }
    : openEnv
      ? { kind: 'env', id: openEnv.id }
      : null;

  const createEnvironment = async () => {
    if (!transport) return;

    try {
      const created = await transport.saveEnvironment({
        id: '',
        name: `Env ${String(named.length + 1)}`,
        variables: [],
        updatedAt: new Date().toISOString(),
      });

      select({ kind: 'env', id: created.id });
      await refreshSnapshot();
      showToast(`Created environment "${created.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to create environment'), 'error');
    }
  };

  const saveEnvironment = async (env: Environment) => {
    if (!transport) return;

    try {
      const saved = await transport.saveEnvironment(
        env.isGlobal ? { ...env, name: 'Globals', isGlobal: true } : env,
      );
      if (env.id === '') select({ kind: 'env', id: saved.id });
      await refreshSnapshot();
      clearDraft(env.id);
      showToast(
        env.isGlobal
          ? 'Globals saved (secrets stored in the OS keychain)'
          : 'Environment saved (secrets stored in the OS keychain)',
        'success',
      );
    } catch (err) {
      showToast(errorMessage(err, 'Failed to save environment'), 'error');

      throw err;
    }
  };

  const deleteEnvironment = async (env: Environment) => {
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

  const saveCollection = async (draft: Collection) => {
    if (!transport) return;

    try {
      // Only what this page edits goes onto the stored copy, so nothing else is overwritten.
      const stored =
        snapshot.collections.find((c) => c.id === draft.id) ?? draft;
      await transport.saveCollection({
        ...stored,
        variables: draft.variables,
        sharedHeaders: draft.sharedHeaders,
      });
      await refreshSnapshot();
      clearCollectionDraft(draft.id);
      showToast(`Saved variables of "${stored.name}"`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to save the collection'), 'error');

      throw err;
    }
  };

  const exportEnv = (env: Environment) => {
    window.dispatchEvent(
      new CustomEvent('tapa:export-env', { detail: { envId: env.id } }),
    );

    return Promise.resolve();
  };

  const revealSecret = async (env: Environment, key: string) => {
    if (!transport) return null;

    try {
      return await transport.revealEnvironmentSecret(env.id, key);
    } catch (err) {
      showToast(
        errorMessage(err, `Could not read "${key}" from the keychain`),
        'error',
      );

      return null;
    }
  };

  const envDraft = openEnv ? drafts[openEnv.id] : undefined;
  const currentEnv = envDraft ?? openEnv;
  const colDraft = pickedCol ? collectionDrafts[pickedCol.id] : undefined;
  const currentCol = colDraft ?? pickedCol;

  const newEnvironmentButton = (
    <Button
      leadingIcon={<Plus className="h-3.5 w-3.5" />}
      onClick={() => {
        void createEnvironment();
      }}
      variant="primary"
    >
      New environment
    </Button>
  );

  return (
    <div className="flex h-full min-h-0 bg-surface">
      <aside className="flex w-[260px] shrink-0 flex-col overflow-y-auto border-r border-line bg-side px-3 py-4">
        <RailHeading icon={<Globe className="h-3 w-3" />}>Globals</RailHeading>
        {globalRows.map((env) => (
          <RailRow
            key={env.id || 'globals'}
            selected={sameRef(openRef, { kind: 'env', id: env.id })}
            label={globalRows.length > 1 ? env.name : 'Globals'}
            detail={
              env.variables.length > 0
                ? String(env.variables.length)
                : undefined
            }
            dirty={env.id in drafts}
            onClick={() => {
              select({ kind: 'env', id: env.id });
            }}
          />
        ))}

        <RailHeading
          icon={<Layers className="h-3 w-3" />}
          action={
            <ActionButton
              title="New environment"
              aria-label="New Environment"
              onClick={() => {
                void createEnvironment();
              }}
              className="grid h-6 w-6 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
            >
              <Plus className="h-4 w-4" />
            </ActionButton>
          }
        >
          Environments
        </RailHeading>
        {named.length === 0 && (
          <p className="px-2.5 pb-1 text-[12px] leading-snug text-subtle">
            One per server you call, such as Local, Staging and Production.
          </p>
        )}
        {named.map((env) => (
          <RailRow
            key={env.id}
            selected={sameRef(openRef, { kind: 'env', id: env.id })}
            label={drafts[env.id]?.name ?? env.name}
            detail={env.id === activeEnvId ? 'Active' : undefined}
            dot={env.id === activeEnvId ? 'active' : 'idle'}
            dirty={env.id in drafts}
            onClick={() => {
              select({ kind: 'env', id: env.id });
            }}
          />
        ))}

        <RailHeading icon={<Boxes className="h-3 w-3" />}>
          Collections
        </RailHeading>
        {snapshot.collections.length === 0 && (
          <p className="px-2.5 pb-1 text-[12px] leading-snug text-subtle">
            Collections you create show up here, with the variables they share.
          </p>
        )}
        {snapshot.collections.length > COLLECTION_FILTER_THRESHOLD && (
          <div className="px-2 pb-1.5">
            <Input
              variant="control"
              aria-label="Filter collections"
              placeholder="Filter collections…"
              value={collectionFilter}
              onChange={(e) => {
                setCollectionFilter(e.target.value);
              }}
              className="w-full"
            />
          </div>
        )}
        {visibleCollections.map((col) => (
          <RailRow
            key={col.id}
            selected={sameRef(openRef, { kind: 'collection', id: col.id })}
            label={col.name}
            detail={
              col.variables.length > 0
                ? String(col.variables.length)
                : undefined
            }
            dirty={col.id in collectionDrafts}
            onClick={() => {
              select({ kind: 'collection', id: col.id });
            }}
          />
        ))}
      </aside>

      <div className="min-w-0 flex-1 overflow-y-auto px-8 py-6">
        <div className="mx-auto flex w-full max-w-[860px] flex-col gap-6">
          {pickedCol && currentCol ? (
            <>
              <ScopeHeader kind="collection" title={pickedCol.name} />
              <div className="h-px bg-line" />
              <CollectionVariablesEditor
                key={pickedCol.id}
                collection={currentCol}
                dirty={colDraft !== undefined}
                onChange={setCollectionDraft}
                onSave={() => saveCollection(currentCol)}
                onDiscard={() => {
                  clearCollectionDraft(pickedCol.id);
                }}
              />
            </>
          ) : (
            currentEnv &&
            openEnv && (
              <>
                <ScopeHeader
                  kind={openEnv.isGlobal ? 'global' : 'environment'}
                  title={openEnv.isGlobal ? 'Globals' : currentEnv.name}
                  extra={
                    !openEnv.isGlobal && openEnv.id === activeEnvId ? (
                      <span className="rounded-md bg-ok-soft px-2 py-0.5 text-[11px] font-bold tracking-[0.06em] text-ok-ink uppercase">
                        Active
                      </span>
                    ) : undefined
                  }
                  actions={newEnvironmentButton}
                />
                <div className="h-px bg-line" />
                <EnvironmentEditor
                  key={openEnv.id || 'globals'}
                  env={currentEnv}
                  dirty={envDraft !== undefined}
                  isActive={activeEnvId === openEnv.id}
                  canDelete={named.length > 1}
                  onChange={setDraft}
                  onSetActive={() => {
                    setActiveEnvId(openEnv.id);
                    showToast(
                      `Switched active environment to "${openEnv.name}"`,
                      'info',
                    );
                  }}
                  onSave={() => saveEnvironment(currentEnv)}
                  onDelete={() => deleteEnvironment(currentEnv)}
                  onExportDotEnv={() => exportEnv(currentEnv)}
                  onRevealSecret={(key) => revealSecret(currentEnv, key)}
                />
              </>
            )
          )}
        </div>
      </div>
    </div>
  );
}

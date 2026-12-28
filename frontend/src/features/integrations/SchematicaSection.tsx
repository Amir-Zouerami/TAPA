import { useState } from 'react';
import { Plus, Link2, Trash2, RefreshCw } from 'lucide-react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type {
  ContractDiffEntry,
  SchematicaProject,
} from '@/shared/types/domain';

import { useAsyncAction } from './useAsyncAction';
import {
  WARN_TEXT,
  TEXT_INPUT,
  DANGER_HOVER,
  SECTION_CARD,
  PRIMARY_BUTTON,
} from './styles';

interface DriftReport {
  instanceId: string;
  projectName: string;
  entries: ContractDiffEntry[];
}

/** Drift is keyed per project so diffing one project never hides another. */
function driftKey(instanceId: string, projectId: string) {
  return `${instanceId}:${projectId}`;
}

/**
 * Registers Schematica instances and lets the user browse, pull and diff their
 * projects. Tokens go straight to the keychain; only the instance row is kept
 * in the snapshot.
 */
export function SchematicaSection() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [token, setToken] = useState('');
  const [projectsByInstance, setProjectsByInstance] = useState<
    Record<string, SchematicaProject[]>
  >({});
  const [drift, setDrift] = useState<Record<string, DriftReport>>({});
  const { run, pending } = useAsyncAction();

  if (!snapshot) return null;

  const addInstance = () => {
    if (!transport || !name.trim() || !url.trim()) return;

    void run('Failed to save Schematica instance', async () => {
      const now = new Date().toISOString();

      const saved = await transport.saveSchematicaInstance(
        {
          id: '',
          name: name.trim(),
          baseUrl: url.trim(),
          authType: 'token',
          healthy: false,
          lastSyncedAt: now,
          updatedAt: now,
        },
        token.trim(),
      );

      setName('');
      setUrl('');
      setToken('');
      await refreshSnapshot();
      showToast(
        saved.healthy
          ? 'Schematica instance saved (token stored in Keychain)'
          : `Saved, but it is not usable yet: ${saved.healthError ?? 'the server did not answer'}`,
        saved.healthy ? 'success' : 'error',
      );
    });
  };

  const deleteInstance = (instanceId: string) => {
    if (!transport) return;

    void run('Failed to delete Schematica instance', async () => {
      await transport.deleteSchematicaInstance(instanceId);
      await refreshSnapshot();
    });
  };

  const loadProjects = (instanceId: string) => {
    if (!transport) return;

    void run('Failed to reach Schematica', async () => {
      const list = await transport.listSchematicaProjects(instanceId);

      setProjectsByInstance((prev) => ({ ...prev, [instanceId]: list }));
    });
  };

  const pullProject = (instanceId: string, projectId: string) => {
    if (!transport) return;

    void run('Contract pull failed', async () => {
      const col = await transport.pullSchematicaProject(instanceId, projectId);

      await refreshSnapshot();
      showToast(`Pulled Schematica project "${col.name}"`, 'success');
      setSidebarSection('collections');
    });
  };

  const diffProject = (
    instanceId: string,
    project: SchematicaProject,
    collectionId: string,
  ) => {
    if (!transport) return;

    void run('Failed to compute contract diff', async () => {
      const entries = await transport.previewSchematicaDiff(
        instanceId,
        project.id,
        collectionId,
      );

      setDrift((prev) => ({
        ...prev,
        [driftKey(instanceId, project.id)]: {
          instanceId,
          projectName: project.name,
          entries,
        },
      }));
    });
  };

  const closeDrift = (key: string) => {
    setDrift((prev) =>
      Object.fromEntries(Object.entries(prev).filter(([k]) => k !== key)),
    );
  };

  return (
    <section className={SECTION_CARD} aria-busy={pending}>
      <div className="mb-3 flex items-center gap-2 text-sm font-semibold text-ink">
        <Link2 className={`h-4 w-4 ${WARN_TEXT}`} />
        Connect to Schematica Instance
      </div>

      <div className="mb-3 grid grid-cols-1 gap-2 sm:grid-cols-4">
        <input
          type="text"
          aria-label="Instance name"
          value={name}
          onChange={(e) => {
            setName(e.target.value);
          }}
          placeholder="Instance Name (e.g. Prod)"
          className={TEXT_INPUT}
        />

        <input
          type="url"
          aria-label="Instance URL"
          value={url}
          onChange={(e) => {
            setUrl(e.target.value);
          }}
          placeholder="https://schematica.internal"
          className={`font-mono sm:col-span-2 ${TEXT_INPUT}`}
        />

        <div className="flex gap-2">
          <input
            type="password"
            aria-label="Access token"
            autoComplete="off"
            value={token}
            onChange={(e) => {
              setToken(e.target.value);
            }}
            placeholder="Access Token"
            className={`w-full font-mono ${TEXT_INPUT}`}
          />

          <button
            type="button"
            disabled={pending}
            onClick={addInstance}
            className={`inline-flex shrink-0 items-center gap-1 ${PRIMARY_BUTTON}`}
          >
            <Plus className="h-3.5 w-3.5" />
            Add
          </button>
        </div>
      </div>

      <div className="flex flex-col gap-2">
        {snapshot.schematicaInstances.map((inst) => (
          <div
            key={inst.id}
            className="rounded-md border border-line bg-canvas p-3"
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2 text-xs">
                <span
                  role="img"
                  aria-label={inst.healthy ? 'Healthy' : 'Unhealthy'}
                  className={`h-2 w-2 rounded-full ${
                    inst.healthy ? 'bg-ok' : 'bg-warn'
                  }`}
                />

                <span className="font-semibold text-ink">
                  {inst.name}
                </span>

                <span className="font-mono text-subtle">
                  {inst.baseUrl}
                </span>
              </div>

              <div className="flex items-center gap-1.5">
                <button
                  type="button"
                  disabled={pending}
                  onClick={() => {
                    loadProjects(inst.id);
                  }}
                  className="inline-flex items-center gap-1 rounded border border-line px-2 py-1 text-xs text-muted hover:bg-sunken disabled:opacity-50"
                >
                  <RefreshCw className="h-3 w-3" />
                  Browse Projects
                </button>

                <button
                  type="button"
                  aria-label="Delete Schematica Instance"
                  disabled={pending}
                  onClick={() => {
                    deleteInstance(inst.id);
                  }}
                  className={`rounded p-1 text-subtle disabled:opacity-50 ${DANGER_HOVER}`}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>

            {!inst.healthy && inst.healthError && (
              <p className="mt-2 text-xs text-warn-ink" role="alert">
                {inst.healthError}
              </p>
            )}

            {projectsByInstance[inst.id] && (
              <div className="mt-2 flex flex-wrap gap-2">
                {projectsByInstance[inst.id]?.map((proj) => {
                  const linkedCol = snapshot.collections.find(
                    (c) =>
                      c.schematicaInstanceId === inst.id &&
                      c.schematicaProjectId === proj.id,
                  );

                  return (
                    <div key={proj.id} className="flex items-center gap-1">
                      <button
                        type="button"
                        disabled={pending}
                        onClick={() => {
                          pullProject(inst.id, proj.id);
                        }}
                        className="rounded border border-line bg-surface px-2.5 py-1 text-xs text-ink hover:border-accent disabled:opacity-50"
                      >
                        Pull {proj.name}
                        {proj.endpointCount > 0
                          ? ` (${String(proj.endpointCount)})`
                          : ''}
                      </button>

                      {linkedCol && (
                        <button
                          type="button"
                          disabled={pending}
                          onClick={() => {
                            diffProject(inst.id, proj, linkedCol.id);
                          }}
                          className={`rounded border border-line px-2 py-1 text-xs hover:bg-sunken disabled:opacity-50 ${WARN_TEXT}`}
                        >
                          Diff
                        </button>
                      )}
                    </div>
                  );
                })}
              </div>
            )}

            {Object.entries(drift)
              .filter(([, report]) => report.instanceId === inst.id)
              .map(([key, report]) => (
                <div
                  key={key}
                  className="mt-2 rounded border border-line bg-surface p-2 text-xs"
                >
                  <div className="mb-1 flex items-center justify-between font-semibold text-ink">
                    <span>
                      Contract Drift: {report.projectName} (
                      {report.entries.length} changes)
                    </span>

                    <button
                      type="button"
                      onClick={() => {
                        closeDrift(key);
                      }}
                      className="text-subtle hover:text-ink"
                    >
                      Close
                    </button>
                  </div>

                  {report.entries.length === 0 ? (
                    <div className="text-subtle">No drift detected.</div>
                  ) : (
                    report.entries.map((d, idx) => (
                      <div
                        key={`${d.path}-${String(idx)}`}
                        className="flex items-center gap-2 font-mono text-[11px]"
                      >
                        <span className={`uppercase ${WARN_TEXT}`}>
                          {d.kind}
                        </span>

                        <span className="text-muted">
                          {d.method} {d.path}
                        </span>

                        <span className="text-subtle">{d.summary}</span>
                      </div>
                    ))
                  )}
                </div>
              ))}
          </div>
        ))}
      </div>
    </section>
  );
}

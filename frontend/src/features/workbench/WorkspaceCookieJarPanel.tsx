import { useState, useEffect } from 'react';
import { Trash2, RefreshCw } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { EmptyState } from '@/shared/ui/EmptyState';
import { Button, ActionButton } from '@/shared/ui/Button';
import type { WorkspaceCookie } from '@/shared/types/domain';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

/**
 * Displays and manages the persistent in-session HTTP cookie jar shared
 * across requests in the current workspace. A single effect loads the list,
 * re-running when the jar changes or the Refresh button bumps `refreshTick`.
 */
export function WorkspaceCookieJarPanel() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const cookieJarVersion = useWorkspaceStore((s) => s.cookieJarVersion);
  const [cookies, setCookies] = useState<WorkspaceCookie[]>([]);
  const [loadedKey, setLoadedKey] = useState<string | null>(null);
  const [refreshTick, setRefreshTick] = useState(0);
  const requestKey = `${String(cookieJarVersion)}:${String(refreshTick)}`;
  const loading = loadedKey !== requestKey;

  useEffect(() => {
    if (!transport) return;

    let cancelled = false;

    transport
      .listWorkspaceCookies()
      .then((list) => {
        if (!cancelled) setCookies(list);
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          showToast(errorMessage(err, 'Failed to load cookie jar'), 'error');
        }
      })
      .finally(() => {
        if (!cancelled) setLoadedKey(requestKey);
      });

    return () => {
      cancelled = true;
    };
  }, [transport, showToast, requestKey]);

  const handleDelete = async (c: WorkspaceCookie) => {
    if (!transport) return;

    try {
      await transport.deleteWorkspaceCookie(c.domain, c.path, c.name);
      setRefreshTick((n) => n + 1);
    } catch (err) {
      showToast(errorMessage(err, 'Failed to delete cookie'), 'error');
    }
  };

  const handleClear = async () => {
    if (!transport) return;

    try {
      await transport.clearWorkspaceCookies();
      setCookies([]);
      showToast('Workspace cookie jar cleared', 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to clear cookie jar'), 'error');
    }
  };

  return (
    <div className="mt-4 rounded-md border border-line bg-surface/60 p-3">
      <div className="mb-2 flex items-center justify-between">
        <div>
          <h4 className="text-[11px] font-semibold text-muted uppercase">
            Session Cookie Jar ({cookies.length})
          </h4>
          <p className="text-[11px] text-subtle">
            Set-Cookie responses are automatically stored and sent to matching
            domains.
          </p>
        </div>

        <div className="flex items-center gap-1.5">
          <Button
            disabled={loading}
            leadingIcon={
              <RefreshCw
                className={`h-3 w-3 ${loading ? 'animate-spin' : ''}`}
              />
            }
            onClick={() => {
              setRefreshTick((n) => n + 1);
            }}
            size="sm"
          >
            Refresh
          </Button>

          {cookies.length > 0 && (
            <Button
              leadingIcon={<Trash2 className="h-3 w-3" />}
              onClick={() => {
                void handleClear();
              }}
              size="sm"
              variant="danger"
            >
              Clear Jar
            </Button>
          )}
        </div>
      </div>

      {cookies.length === 0 ? (
        <EmptyState variant="caption">
          No session cookies captured yet.
        </EmptyState>
      ) : (
        <div className="max-h-48 overflow-auto rounded border border-line">
          <table className="w-full min-w-[480px] text-left font-mono text-[11px]">
            <thead className="bg-sunken text-[10px] text-subtle uppercase">
              <tr>
                <th className="px-2 py-1.5">Domain</th>
                <th className="px-2 py-1.5">Path</th>
                <th className="px-2 py-1.5">Name</th>
                <th className="px-2 py-1.5">Value</th>
                <th className="px-2 py-1.5">Flags</th>
                <th className="w-8 px-2 py-1.5" />
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {cookies.map((c) => (
                <tr
                  key={`${c.domain}|${c.path}|${c.name}`}
                  className="hover:bg-sunken/40"
                >
                  <td className="px-2 py-1 text-muted">{c.domain}</td>
                  <td className="px-2 py-1 text-subtle">{c.path}</td>
                  <td className="px-2 py-1 font-semibold text-accent">
                    {c.name}
                  </td>
                  <td className="max-w-[180px] truncate px-2 py-1 text-ink">
                    {c.value}
                  </td>
                  <td className="px-2 py-1 text-subtle">
                    {[c.secure ? 'Secure' : '', c.httpOnly ? 'HttpOnly' : '']
                      .filter(Boolean)
                      .join(', ') || '—'}
                  </td>
                  <td className="px-2 py-1 text-right">
                    <ActionButton
                      onClick={() => {
                        void handleDelete(c);
                      }}
                      title="Delete cookie"
                      aria-label={`Delete cookie ${c.name}`}
                      className={`rounded p-0.5 text-subtle hover:bg-sunken hover:text-danger-ink ${focusRing}`}
                    >
                      <Trash2 className="h-3 w-3" />
                    </ActionButton>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

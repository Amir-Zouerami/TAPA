import { useState, useEffect } from 'react';
import { Trash2, RefreshCw, ShieldCheck, ShieldAlert } from 'lucide-react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

const btnSecondary =
  'inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-line-strong bg-surface px-3 text-[12.5px] font-semibold text-ink transition-colors hover:bg-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-45';

/** Settings > Security page matching the flat Campfire Lantern inset-divider layout. */
export function SecuritySection() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [keychain, setKeychain] = useState<{
    degraded: boolean;
    message: string;
  } | null>(null);
  const [checkingKeychain, setCheckingKeychain] = useState(false);
  const [clearingCache, setClearingCache] = useState(false);
  const [clearingCookies, setClearingCookies] = useState(false);

  const loadKeychainStatus = async () => {
    if (!transport) return;
    setCheckingKeychain(true);
    try {
      const status = await transport.getSecretStorageStatus();
      setKeychain(status);
    } catch (err) {
      setKeychain({
        degraded: true,
        message:
          err instanceof Error
            ? err.message
            : 'Unable to check OS keychain status.',
      });
    } finally {
      setCheckingKeychain(false);
    }
  };

  useEffect(() => {
    if (!transport) return;
    let active = true;
    void transport
      .getSecretStorageStatus()
      .then((status) => {
        if (active) setKeychain(status);
      })
      .catch((err: unknown) => {
        if (active) {
          setKeychain({
            degraded: true,
            message:
              err instanceof Error
                ? err.message
                : 'Unable to check OS keychain status.',
          });
        }
      });

    return () => {
      active = false;
    };
  }, [transport]);

  const handleClearSecretCache = async () => {
    if (!transport) return;
    setClearingCache(true);
    try {
      await transport.clearExternalSecretCache();
      showToast('External secret cache cleared', 'success');
    } catch (err) {
      showToast(
        err instanceof Error ? err.message : 'Failed to clear secret cache',
        'error',
      );
    } finally {
      setClearingCache(false);
    }
  };

  const handleClearCookies = async () => {
    if (!transport) return;
    setClearingCookies(true);
    try {
      await transport.clearWorkspaceCookies();
      showToast('Workspace cookies cleared', 'success');
    } catch (err) {
      showToast(
        err instanceof Error ? err.message : 'Failed to clear cookies',
        'error',
      );
    } finally {
      setClearingCookies(false);
    }
  };

  return (
    <div className="flex flex-col divide-y divide-line">
      <div className="flex items-start justify-between gap-4 py-3.5 first:pt-0">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <span className="text-[13.5px] font-semibold text-ink">
              OS keychain storage
            </span>
            {keychain &&
              (keychain.degraded ? (
                <span className="inline-flex items-center gap-1 rounded-full bg-warn-soft px-2 py-0.5 text-[11px] font-bold text-warn-ink">
                  <ShieldAlert className="h-3 w-3" />
                  Degraded
                </span>
              ) : (
                <span className="inline-flex items-center gap-1 rounded-full bg-ok-soft px-2 py-0.5 text-[11px] font-bold text-ok-ink">
                  <ShieldCheck className="h-3 w-3" />
                  Active
                </span>
              ))}
          </div>
          <div className="mt-0.5 text-[12.5px] text-muted">
            {keychain?.degraded
              ? keychain.message ||
                'OS keychain is unavailable; secrets may use a weaker fallback.'
              : 'Environment secrets, PostgreSQL DSNs, BYOB tokens, and HTTP MCP bearer tokens are stored in your OS keychain.'}
          </div>
        </div>
        <button
          type="button"
          className={btnSecondary}
          disabled={!transport || checkingKeychain}
          onClick={() => {
            void loadKeychainStatus();
          }}
        >
          <RefreshCw
            className={`h-3.5 w-3.5 ${checkingKeychain ? 'animate-spin' : ''}`}
          />
          Check
        </button>
      </div>

      <div className="flex items-center justify-between gap-4 py-3.5">
        <div className="min-w-0">
          <div className="text-[13.5px] font-semibold text-ink">
            External secret cache
          </div>
          <div className="mt-0.5 text-[12.5px] text-muted">
            Clears cached <code className="font-mono text-ink">vault://</code>,{' '}
            <code className="font-mono text-ink">op://</code>, and{' '}
            <code className="font-mono text-ink">awssm://</code> values so
            rotated secrets are fetched immediately.
          </div>
        </div>
        <button
          type="button"
          className={btnSecondary}
          disabled={!transport || clearingCache}
          onClick={() => {
            void handleClearSecretCache();
          }}
        >
          <Trash2 className="h-3.5 w-3.5" />
          Clear cache
        </button>
      </div>

      <div className="flex items-center justify-between gap-4 py-3.5">
        <div className="min-w-0">
          <div className="text-[13.5px] font-semibold text-ink">
            Workspace cookie jar
          </div>
          <div className="mt-0.5 text-[12.5px] text-muted">
            Removes all session cookies stored for the current workspace.
          </div>
        </div>
        <button
          type="button"
          className={btnSecondary}
          disabled={!transport || clearingCookies}
          onClick={() => {
            void handleClearCookies();
          }}
        >
          <Trash2 className="h-3.5 w-3.5" />
          Clear cookies
        </button>
      </div>

      <div className="py-3.5">
        <div className="text-[13.5px] font-semibold text-ink">
          Safe defaults
        </div>
        <div className="mt-0.5 text-[12.5px] text-muted">
          Secrets are excluded from <code className="font-mono text-ink">.env</code>{' '}
          exports by default, scrubbed from history and agent outputs, and
          never stored in plaintext SQLite rows.
        </div>
      </div>
    </div>
  );
}

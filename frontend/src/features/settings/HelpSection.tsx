import type { UserSettings } from '@/shared/types/domain';
import { useUpdateStore } from '@/shared/stores/useUpdateStore';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { SECTION_CLASS } from './fieldStyles';
import { AgentsSwitchRow } from './AgentsSwitchRow';

interface HelpSectionProps {
  settings: UserSettings;
  patch: (edits: Partial<UserSettings>) => void;
}

const BUTTON_CLASS =
  'h-9 rounded-[9px] border border-line-strong px-4 text-[13px] font-semibold text-ink hover:bg-sunken disabled:cursor-not-allowed disabled:opacity-50';

/** Version, update checks, the guided tour and a way into the Guide. */
export function HelpSection({ settings, patch }: HelpSectionProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const setSidebarSection = useWorkspaceStore((s) => s.setSidebarSection);
  const setShortcutsDialogOpen = useWorkspaceStore(
    (s) => s.setShortcutsDialogOpen,
  );

  const app = useUpdateStore((s) => s.app);
  const status = useUpdateStore((s) => s.status);
  const checking = useUpdateStore((s) => s.checking);
  const error = useUpdateStore((s) => s.error);
  const check = useUpdateStore((s) => s.check);

  const version = app?.version ?? status?.current ?? '';

  const handleCheck = async () => {
    if (!transport) return;
    const result = await check(transport, true);
    if (result && !result.available) {
      showToast(`TAPA ${result.current} is the latest version`, 'success');
    }
  };

  const handleDownload = async () => {
    if (!transport) return;
    try {
      await transport.openReleasePage();
    } catch {
      showToast('Could not open the browser', 'error');
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h2 className="text-[16px] font-extrabold text-ink">
          TAPA — The Actual Postman Alternative
        </h2>
        <p className="mt-1 text-[13.5px] text-muted">
          Your APIs. Your machine. Local-first HTTP and realtime client.
        </p>
        <p className="mt-2 text-[13px] text-muted" data-testid="app-version">
          <strong className="font-semibold text-ink">
            Version {version || '—'}
          </strong>
          {app ? ` · ${app.os}/${app.arch}` : ''}
        </p>
      </div>

      <div className="flex flex-wrap gap-2.5">
        <button
          type="button"
          onClick={() => {
            window.dispatchEvent(new CustomEvent('tapa:replay-welcome'));
          }}
          className={BUTTON_CLASS}
        >
          Replay welcome tour
        </button>
        <button
          type="button"
          onClick={() => {
            setShortcutsDialogOpen(true);
          }}
          className={BUTTON_CLASS}
        >
          Keyboard shortcuts
        </button>
        <button
          type="button"
          onClick={() => {
            setSidebarSection('guide');
          }}
          className={BUTTON_CLASS}
        >
          Open Guide
        </button>
      </div>

      <section className={SECTION_CLASS}>
        <h3 className="text-[13px] font-extrabold text-ink">Updates</h3>
        <AgentsSwitchRow
          label="Check for updates automatically"
          description="When TAPA starts, and then once a day, it asks GitHub for the newest release. Nothing about you or your computer is sent. Turn this off and TAPA never checks unless you press the button below."
          checked={settings.checkForUpdates}
          onChange={(next) => {
            patch({ checkForUpdates: next });
          }}
        />

        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            disabled={checking || !transport}
            onClick={() => {
              void handleCheck();
            }}
            className={BUTTON_CLASS}
          >
            {checking ? 'Checking…' : 'Check now'}
          </button>

          {status?.available && (
            <button
              type="button"
              onClick={() => {
                void handleDownload();
              }}
              className="h-9 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white hover:brightness-110"
            >
              Download {status.latest}
            </button>
          )}

          <span className="text-[12.5px] text-muted" role="status">
            {error
              ? error
              : status?.available
                ? `TAPA ${status.latest} is available.`
                : status
                  ? `You are on the latest version (${status.current}).`
                  : ''}
          </span>
        </div>

        {status?.available && (
          <p className="mt-3 text-[12.5px] text-muted">
            Download opens the release page in your browser. Install it over
            this version; your workspaces and settings stay where they are.
          </p>
        )}
      </section>
    </div>
  );
}

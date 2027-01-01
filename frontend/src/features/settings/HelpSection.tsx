import { Button } from '@/shared/ui/Button';
import { SectionCard } from '@/shared/ui/SectionCard';
import type { UserSettings } from '@/shared/types/domain';
import { useUpdateStore } from '@/shared/stores/useUpdateStore';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { AgentsSwitchRow } from './AgentsSwitchRow';

interface HelpSectionProps {
  settings: UserSettings;
  patch: (edits: Partial<UserSettings>) => void;
}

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
        <Button
          onClick={() => {
            window.dispatchEvent(new CustomEvent('tapa:replay-welcome'));
          }}
        >
          Replay welcome tour
        </Button>
        <Button
          onClick={() => {
            setShortcutsDialogOpen(true);
          }}
        >
          Keyboard shortcuts
        </Button>
        <Button
          onClick={() => {
            setSidebarSection('guide');
          }}
        >
          Open Guide
        </Button>
      </div>

      <SectionCard as="section" variant="flat">
        <h3 className="text-[13px] font-extrabold text-ink">Updates</h3>
        <AgentsSwitchRow
          label="Check for updates automatically"
          description="When TAPA starts, and then once a day, it asks GitHub for the newest release. Nothing about you or your computer is sent. Turn this off and TAPA never checks unless you press the button below."
          checked={settings.checkForUpdates}
          onChange={(next) => {
            patch({ checkForUpdates: next });
          }}
        />

        <div className="flex flex-wrap items-center gap-3 pt-3.5">
          <Button
            disabled={checking || !transport}
            onClick={() => {
              void handleCheck();
            }}
          >
            {checking ? 'Checking…' : 'Check now'}
          </Button>

          {status?.available && (
            <Button
              onClick={() => {
                void handleDownload();
              }}
              variant="primary"
            >
              Download {status.latest}
            </Button>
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
      </SectionCard>
    </div>
  );
}

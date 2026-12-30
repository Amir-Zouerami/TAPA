import { Save } from 'lucide-react';
import { useState, useEffect } from 'react';

import { SETTINGS_PAGES } from '@/shared/lib/settingsPages';
import { DEFAULT_AGENT_SETTINGS } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { HelpSection } from './HelpSection';
import { errorMessage } from './settingsLogic';
import { AgentsSection } from './AgentsSection';
import { SecuritySection } from './SecuritySection';
import { WorkspaceSection } from './WorkspaceSection';
import { useDraftSettings, saveSettingsDraft } from './useSettingsSave';
import {
  TransportSection,
  AppearanceSection,
  KeybindingsSection,
  StorageSyncSection,
} from './SettingsSections';

/**
 * Split-page Preferences matching Campfire Lantern 2.0: left section list,
 * far-right scrollbar on the right pane, and a centred 760px content column.
 */
export function SettingsView() {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const activePage = useWorkspaceStore((s) => s.settingsPage);
  const setActivePage = useWorkspaceStore((s) => s.setSettingsPage);

  const { settings, changes, draft } = useDraftSettings();
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const setSettingsDirty = useWorkspaceStore((s) => s.setSettingsDirty);
  const [pgStatus, setPgStatus] = useState<string | null>(null);

  const dirty = changes.length > 0;

  // Tells the app there are unsaved settings, so leaving this page asks first.
  useEffect(() => {
    setSettingsDirty(dirty);
  }, [dirty, setSettingsDirty]);
  useEffect(
    () => () => {
      setSettingsDirty(false);
    },
    [setSettingsDirty],
  );

  if (!snapshot || !settings) return null;

  const handleSave = async () => {
    await saveSettingsDraft();
  };

  const handleDisableAgentsNow = async () => {
    if (!transport) return;

    const currentAgent = snapshot.settings.agent ?? DEFAULT_AGENT_SETTINGS;
    const nextSettings = {
      ...snapshot.settings,
      agent: { ...currentAgent, enabled: false },
    };

    try {
      await transport.saveSettings(nextSettings);
      await refreshSnapshot();
      draft.patch({ agent: nextSettings.agent });
      showToast('All agent access disabled', 'success');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to disable agents'), 'error');
    }
  };

  const handleTestPostgres = async () => {
    if (!transport || !settings.postgresDsn) return;

    setPgStatus('Testing...');

    try {
      await transport.testPostgresConnection(settings.postgresDsn);
      setPgStatus('Connected successfully');
    } catch (err) {
      setPgStatus(errorMessage(err, 'Connection failed'));
    }
  };

  const meta =
    SETTINGS_PAGES.find((p) => p.id === activePage) ?? SETTINGS_PAGES[0];

  return (
    <div className="flex h-full min-h-0 bg-surface">
      {/* Left navigation list */}
      <aside className="flex w-[240px] shrink-0 flex-col border-r border-line bg-side px-3 py-4">
        <div className="px-2 text-[10.5px] font-bold tracking-[0.09em] text-muted uppercase">
          Settings
        </div>
        <nav className="mt-3 flex flex-1 flex-col gap-0.5 overflow-y-auto">
          {SETTINGS_PAGES.map((page) => {
            const on = activePage === page.id;
            return (
              <button
                key={page.id}
                type="button"
                onClick={() => {
                  setActivePage(page.id);
                }}
                className={`w-full rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors ${
                  on
                    ? 'bg-sunken font-bold text-ink'
                    : 'font-medium text-muted hover:bg-sunken hover:text-ink'
                }`}
              >
                {page.label}
              </button>
            );
          })}
        </nav>
      </aside>

      {/* Right pane: far-right scrollbar, centred 760px column */}
      <div className="min-w-0 flex-1 overflow-y-auto px-8 py-8">
        <div className="mx-auto w-full max-w-[760px]">
          <div className="flex flex-wrap items-end justify-between gap-4">
            <div>
              <span className="text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
                {meta?.eyebrow}
              </span>
              <h1 className="mt-1 text-[28px] font-extrabold tracking-[-0.025em] text-ink">
                {meta?.label}
              </h1>
              <p className="mt-1 text-[14px] text-muted">{meta?.description}</p>
            </div>

            <div className="flex items-center gap-2">
              {dirty && (
                <>
                  <span className="rounded-md bg-warn-soft px-2 py-1 text-[11px] font-semibold text-warn-ink">
                    Unsaved
                  </span>
                  <button
                    type="button"
                    onClick={draft.reset}
                    className="h-9 rounded-[9px] border border-line-strong px-3 text-[12.5px] font-semibold text-muted hover:bg-sunken hover:text-ink"
                  >
                    Discard
                  </button>
                </>
              )}
              <button
                type="button"
                onClick={() => {
                  void handleSave();
                }}
                className="inline-flex h-9 items-center gap-1.5 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-all hover:brightness-110"
              >
                <Save className="h-3.5 w-3.5" />
                Save
              </button>
            </div>
          </div>

          <div className="my-5 h-px bg-line" />

          {activePage === 'appearance' && (
            <AppearanceSection settings={settings} patch={draft.patch} />
          )}

          {activePage === 'requests' && (
            <TransportSection settings={settings} patch={draft.patch} />
          )}

          {activePage === 'workspace' && <WorkspaceSection />}

          {activePage === 'storage' && (
            <StorageSyncSection
              settings={settings}
              patch={draft.patch}
              byobToken={draft.byobToken}
              clearByobToken={draft.clearByobToken}
              byobPassphrase={draft.byobPassphrase}
              clearByobPassphrase={draft.clearByobPassphrase}
              onByobToken={draft.setByobToken}
              onToggleClearToken={draft.toggleClearByobToken}
              onByobPassphrase={draft.setByobPassphrase}
              onToggleClearPassphrase={draft.toggleClearByobPassphrase}
              pgStatus={pgStatus}
              onTestPostgres={() => {
                void handleTestPostgres();
              }}
            />
          )}

          {activePage === 'keybindings' && (
            <KeybindingsSection settings={settings} patch={draft.patch} />
          )}

          {activePage === 'security' && <SecuritySection />}

          {activePage === 'agents' && (
            <AgentsSection
              settings={settings}
              patch={draft.patch}
              onDisableNow={() => {
                void handleDisableAgentsNow();
              }}
            />
          )}

          {activePage === 'help' && (
            <HelpSection settings={settings} patch={draft.patch} />
          )}
        </div>
      </div>
    </div>
  );
}

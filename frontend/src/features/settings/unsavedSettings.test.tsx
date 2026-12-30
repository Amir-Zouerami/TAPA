import { it, vi, expect, describe, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';

import type { UserSettings } from '@/shared/types/domain';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { describeSettingsChanges } from './settingsLogic';
import { useSettingsDraftStore } from './useSettingsDraftStore';
import { UnsavedSettingsDialog } from './UnsavedSettingsDialog';

const saved = {
  theme: 'dark',
  accent: 'blue',
  uiFontSize: 14,
  followRedirects: true,
  checkForUpdates: true,
  agent: { enabled: true, allowRead: true, allowEdit: false },
  keybindings: [
    { action: 'save_request', label: 'Save Request', shortcut: 'Mod+S' },
  ],
} as unknown as UserSettings;

const none = {
  byobToken: '',
  clearByobToken: false,
  byobPassphrase: '',
  clearByobPassphrase: false,
};

describe('describeSettingsChanges', () => {
  it('names each changed setting', () => {
    const draft = {
      ...saved,
      theme: 'light',
      checkForUpdates: false,
      agent: { ...saved.agent, allowEdit: true },
      keybindings: [
        {
          action: 'save_request',
          label: 'Save Request',
          shortcut: 'Mod+Shift+S',
        },
      ],
    } as unknown as UserSettings;

    expect(describeSettingsChanges(saved, draft, none)).toEqual([
      'Theme',
      'Check for updates automatically',
      'Agents: allow editing',
      'Shortcut: Save Request',
    ]);
  });

  it('ignores a value edited back to what is saved', () => {
    expect(
      describeSettingsChanges(saved, { ...saved, uiFontSize: 14 }, none),
    ).toEqual([]);
  });

  it('names BYOB secrets without showing them', () => {
    const out = describeSettingsChanges(saved, saved, {
      ...none,
      byobToken: 'secret',
      clearByobPassphrase: true,
    });
    expect(out).toEqual([
      'BYOB sync token',
      'BYOB encryption passphrase (will be cleared)',
    ]);
  });
});

describe('leaving Settings with unsaved changes', () => {
  const saveSettings = vi.fn(() => Promise.resolve(saved));

  beforeEach(() => {
    vi.clearAllMocks();
    useSettingsDraftStore.getState().reset();
    useWorkspaceStore.setState({
      transport: { saveSettings } as unknown as WorkspaceTransport,
      snapshot: { settings: saved } as never,
      refreshSnapshot: () => Promise.resolve(),
      showToast: vi.fn(),
      sidebarSection: 'settings',
      settingsDirty: true,
      pendingLeave: null,
    });
    useSettingsDraftStore.getState().patch({ theme: 'light' });
  });

  it('holds the move and asks, naming what changed', () => {
    useWorkspaceStore.getState().setSidebarSection('collections');

    expect(useWorkspaceStore.getState().sidebarSection).toBe('settings');
    expect(useWorkspaceStore.getState().pendingLeave).toBe('collections');

    render(<UnsavedSettingsDialog />);
    expect(screen.getByText('Theme')).toBeTruthy();
  });

  it('does not ask when nothing changed', () => {
    useWorkspaceStore.setState({ settingsDirty: false });
    useWorkspaceStore.getState().setSidebarSection('collections');

    expect(useWorkspaceStore.getState().sidebarSection).toBe('collections');
  });

  it('saves then leaves', async () => {
    useWorkspaceStore.getState().setSidebarSection('collections');
    render(<UnsavedSettingsDialog />);

    fireEvent.click(screen.getByRole('button', { name: 'Save', hidden: true }));

    await waitFor(() => {
      expect(useWorkspaceStore.getState().sidebarSection).toBe('collections');
    });
    expect(saveSettings).toHaveBeenCalledOnce();
  });

  it('discards the edits and leaves', () => {
    useWorkspaceStore.getState().setSidebarSection('collections');
    render(<UnsavedSettingsDialog />);

    fireEvent.click(
      screen.getByRole('button', { name: 'Discard', hidden: true }),
    );

    expect(useWorkspaceStore.getState().sidebarSection).toBe('collections');
    expect(useSettingsDraftStore.getState().edits).toEqual({});
    expect(saveSettings).not.toHaveBeenCalled();
  });

  it('stays on Settings when told to keep editing', () => {
    useWorkspaceStore.getState().setSidebarSection('collections');
    render(<UnsavedSettingsDialog />);

    fireEvent.click(
      screen.getByRole('button', { name: 'Keep editing', hidden: true }),
    );

    expect(useWorkspaceStore.getState().sidebarSection).toBe('settings');
    expect(useWorkspaceStore.getState().pendingLeave).toBeNull();
    expect(useSettingsDraftStore.getState().edits).toEqual({ theme: 'light' });
  });
});

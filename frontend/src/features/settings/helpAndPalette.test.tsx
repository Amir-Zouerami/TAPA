import { it, vi, expect, describe, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';

import { CommandPalette } from '@/app/CommandPalette';
import { SETTINGS_PAGES } from '@/shared/lib/settingsPages';
import { useUpdateStore } from '@/shared/stores/useUpdateStore';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type { UpdateStatus, UserSettings } from '@/shared/types/domain';

import { HelpSection } from './HelpSection';

const settings = {
  checkForUpdates: true,
  keybindings: [],
} as unknown as UserSettings;

function transportWith(status: UpdateStatus) {
  return {
    checkForUpdates: vi.fn().mockResolvedValue(status),
    openReleasePage: vi.fn().mockResolvedValue(undefined),
  } as unknown as WorkspaceTransport;
}

const status = (over: Partial<UpdateStatus> = {}): UpdateStatus => ({
  current: '1.0.0',
  latest: '1.0.0',
  available: false,
  skipped: false,
  url: '',
  notes: '',
  ...over,
});

describe('command palette and settings pages', () => {
  beforeEach(() => {
    window.HTMLElement.prototype.scrollIntoView = vi.fn();
    globalThis.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    };
    useWorkspaceStore.setState({
      snapshot: {
        settings,
        requests: [],
        environments: [],
      } as never,
      commandPaletteOpen: true,
      sidebarSection: 'collections',
      settingsPage: 'appearance',
    });
  });

  it('knows every settings page and lets "about" find Help & about', () => {
    const help = SETTINGS_PAGES.find((p) => p.id === 'help');
    expect(help?.label).toBe('Help & about');
    expect(help?.keywords).toContain('about');
    expect(SETTINGS_PAGES.map((p) => p.id)).toHaveLength(8);
  });

  it('searches settings pages and opens the one chosen', async () => {
    render(<CommandPalette onRunCommand={vi.fn()} />);

    fireEvent.change(screen.getByPlaceholderText(/search requests/i), {
      target: { value: 'about' },
    });

    const item = await screen.findByText('Settings → Help & about');
    fireEvent.click(item);

    const state = useWorkspaceStore.getState();
    expect(state.sidebarSection).toBe('settings');
    expect(state.settingsPage).toBe('help');
    expect(state.commandPaletteOpen).toBe(false);
  });

  it('finds a page by what it holds, not only by its name', async () => {
    render(<CommandPalette onRunCommand={vi.fn()} />);

    fireEvent.change(screen.getByPlaceholderText(/search requests/i), {
      target: { value: 'proxy' },
    });

    expect(await screen.findByText('Settings → Requests')).toBeTruthy();
  });
});

describe('Help & about', () => {
  beforeEach(() => {
    useUpdateStore.setState({
      app: { version: '1.0.0', os: 'linux', arch: 'amd64' },
      status: null,
      checking: false,
      error: '',
    });
  });

  it('shows the version', () => {
    useWorkspaceStore.setState({ transport: transportWith(status()) });
    render(<HelpSection settings={settings} patch={vi.fn()} />);

    expect(screen.getByTestId('app-version').textContent).toContain(
      'Version 1.0.0',
    );
  });

  it('turns automatic checks off through the settings draft', () => {
    useWorkspaceStore.setState({ transport: transportWith(status()) });
    const patch = vi.fn();
    render(<HelpSection settings={settings} patch={patch} />);

    fireEvent.click(
      screen.getByRole('switch', { name: 'Check for updates automatically' }),
    );
    expect(patch).toHaveBeenCalledWith({ checkForUpdates: false });
  });

  it('offers the download when a newer release exists', async () => {
    const transport = transportWith(
      status({ latest: '1.1.0', available: true }),
    );
    useWorkspaceStore.setState({ transport });
    render(<HelpSection settings={settings} patch={vi.fn()} />);

    fireEvent.click(screen.getByRole('button', { name: 'Check now' }));
    const download = await screen.findByRole('button', {
      name: 'Download 1.1.0',
    });
    fireEvent.click(download);

    await waitFor(() => {
      expect(
        (transport as unknown as { openReleasePage: () => void })
          .openReleasePage,
      ).toHaveBeenCalled();
    });
    expect(screen.getByText('TAPA 1.1.0 is available.')).toBeTruthy();
  });

  it('says when it could not check', async () => {
    const transport = {
      checkForUpdates: vi
        .fn()
        .mockRejectedValue(new Error('could not reach GitHub')),
    } as unknown as WorkspaceTransport;
    useWorkspaceStore.setState({ transport });
    render(<HelpSection settings={settings} patch={vi.fn()} />);

    fireEvent.click(screen.getByRole('button', { name: 'Check now' }));
    expect(await screen.findByText('could not reach GitHub')).toBeTruthy();
  });
});

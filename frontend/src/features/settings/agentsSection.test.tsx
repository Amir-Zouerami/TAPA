import { it, vi, expect, describe, afterEach } from 'vitest';
import { render, screen, waitFor, cleanup } from '@testing-library/react';

import { KEYCHAIN_PLACEHOLDER } from '@/shared/lib/secrets';
import type { WorkspaceTransport } from '@/shared/ports/transport';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  type UserSettings,
  DEFAULT_AGENT_SETTINGS,
} from '@/shared/types/domain';

import { AgentsSection } from './AgentsSection';

function settings(httpToken: string): UserSettings {
  return {
    theme: 'dark',
    editorThemeLight: 'lantern-light',
    editorThemeDark: 'lantern-dark',
    uiFontSize: 14,
    editorFontSize: 13,
    maxHistory: 300,
    defaultTimeoutMs: 30000,
    verifySslDefault: true,
    followRedirects: true,
    maxRedirects: 10,
    checkForUpdates: true,
    storageBackend: 'sqlite',
    keybindings: [],
    agent: {
      ...DEFAULT_AGENT_SETTINGS,
      httpEnabled: true,
      httpPort: 18741,
      httpToken,
    },
  };
}

function useTransport(overrides: Partial<WorkspaceTransport>) {
  const transport = {
    listAgentAudit: () => Promise.resolve([]),
    listAgentSessions: () => Promise.resolve([]),
    getAgentHttpStatus: () =>
      Promise.resolve({ running: true, address: '127.0.0.1:18741', error: '' }),
    revealAgentHttpToken: () => Promise.resolve('the-real-token'),
    ...overrides,
  } as unknown as WorkspaceTransport;

  useWorkspaceStore.setState({ transport });
}

afterEach(cleanup);

describe('Agents settings', () => {
  it('puts the real token in the client snippet once it is saved to the keychain', async () => {
    useTransport({});

    render(
      <AgentsSection
        settings={settings(KEYCHAIN_PLACEHOLDER)}
        patch={vi.fn()}
        onDisableNow={vi.fn()}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText(/Bearer the-real-token/)).toBeTruthy();
    });
    expect(screen.queryByText(new RegExp(KEYCHAIN_PLACEHOLDER))).toBeNull();
  });

  it('uses the token being typed before it is saved', async () => {
    const reveal = vi.fn(() => Promise.resolve('should-not-be-used'));
    useTransport({ revealAgentHttpToken: reveal });

    render(
      <AgentsSection
        settings={settings('draft-token')}
        patch={vi.fn()}
        onDisableNow={vi.fn()}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText(/Bearer draft-token/)).toBeTruthy();
    });
    expect(reveal).not.toHaveBeenCalled();
  });

  it('tells the user when the port is already taken', async () => {
    useTransport({
      getAgentHttpStatus: () =>
        Promise.resolve({
          running: false,
          address: '',
          error: 'Port 18741 is not available. Pick a different port.',
        }),
    });

    render(
      <AgentsSection
        settings={settings('draft-token')}
        patch={vi.fn()}
        onDisableNow={vi.fn()}
      />,
    );

    await waitFor(() => {
      expect(screen.getByRole('alert').textContent).toContain('Port 18741');
    });
  });
});

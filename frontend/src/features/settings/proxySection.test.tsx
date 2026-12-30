import { it, vi, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import type { UserSettings } from '@/shared/types/domain';

import { TransportSection } from './SettingsSections';

function settings(over: Partial<UserSettings> = {}): UserSettings {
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
    ...over,
  };
}

describe('Proxy settings', () => {
  it('defaults to the system proxy and hides the custom fields', () => {
    render(<TransportSection settings={settings()} patch={vi.fn()} />);

    expect(screen.getByText('Use system proxy (default)')).toBeTruthy();
    expect(screen.queryByLabelText('Proxy URL')).toBeNull();
    expect(screen.queryByLabelText('Proxy bypass list')).toBeNull();
  });

  it('shows the URL and bypass list for a custom proxy and saves edits', () => {
    const patch = vi.fn();
    render(
      <TransportSection
        settings={settings({ proxyMode: 'custom', proxyUrl: 'http://p:1' })}
        patch={patch}
      />,
    );

    expect(screen.getByLabelText('Proxy URL')).toBeTruthy();

    fireEvent.change(screen.getByLabelText('Proxy bypass list'), {
      target: { value: '*.corp.test' },
    });
    expect(patch).toHaveBeenCalledWith({ proxyBypass: '*.corp.test' });
  });

  it('lets the user pick a mode', () => {
    const patch = vi.fn();
    render(<TransportSection settings={settings()} patch={patch} />);

    fireEvent.click(screen.getByLabelText('Proxy mode'));
    fireEvent.click(screen.getByText('No proxy'));
    expect(patch).toHaveBeenCalledWith({ proxyMode: 'none' });
  });
});

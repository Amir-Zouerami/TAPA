import { useState, useEffect, useCallback } from 'react';

import type { ThemeMode, AccentPreset } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

interface UseAppThemeOptions {
  themeSetting: ThemeMode;
  accentSetting: AccentPreset;
  uiFontSize?: number;
  workspaceColor?: string;
}

/**
 * Synchronises the active theme, accent preset, UI font size, and workspace
 * colour onto <html>, tracking prefers-color-scheme when set to "system".
 */
export function useAppTheme({
  themeSetting,
  accentSetting,
  uiFontSize,
  workspaceColor,
}: UseAppThemeOptions) {
  const [systemTheme, setSystemTheme] = useState<'dark' | 'light'>(() =>
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-color-scheme: light)').matches
      ? 'light'
      : 'dark',
  );

  const effectiveTheme: 'dark' | 'light' =
    themeSetting === 'system' ? systemTheme : themeSetting;

  useEffect(() => {
    if (uiFontSize) {
      document.documentElement.style.fontSize = `${String(uiFontSize)}px`;
    }
    document.documentElement.dataset.accent = accentSetting;
    document.documentElement.dataset.theme = effectiveTheme;

    if (workspaceColor) {
      document.documentElement.style.setProperty(
        '--cl-workspace',
        workspaceColor,
      );
    } else {
      document.documentElement.style.removeProperty('--cl-workspace');
    }

    if (themeSetting !== 'system' || typeof window.matchMedia !== 'function') {
      return;
    }

    const mq = window.matchMedia('(prefers-color-scheme: light)');
    const onChange = (event: MediaQueryListEvent) => {
      setSystemTheme(event.matches ? 'light' : 'dark');
    };
    mq.addEventListener('change', onChange);
    return () => {
      mq.removeEventListener('change', onChange);
    };
  }, [themeSetting, effectiveTheme, accentSetting, uiFontSize, workspaceColor]);

  const toggleTheme = useCallback(() => {
    const prevTheme = effectiveTheme;
    const nextTheme: 'dark' | 'light' =
      prevTheme === 'dark' ? 'light' : 'dark';
    document.documentElement.dataset.theme = nextTheme;

    const state = useWorkspaceStore.getState();
    if (state.transport && state.snapshot) {
      const nextSettings = { ...state.snapshot.settings, theme: nextTheme };
      void state.transport
        .saveSettings(nextSettings)
        .then(() => state.refreshSnapshot())
        .catch(() => {
          document.documentElement.dataset.theme = prevTheme;
          state.showToast('Failed to save theme setting', 'error');
        });
    }
  }, [effectiveTheme]);

  return { effectiveTheme, toggleTheme };
}

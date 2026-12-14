import type { ThemeMode } from '@/shared/types/domain';
import { useMediaQuery } from '@/shared/lib/useMediaQuery';

/**
 * Collapses the user's theme preference (`system` included) into the concrete
 * `light`/`dark` value the UI should render, following the OS setting live.
 */
export function useResolvedTheme(theme: ThemeMode): 'light' | 'dark' {
  const systemPrefersLight = useMediaQuery('(prefers-color-scheme: light)');

  if (theme === 'system') return systemPrefersLight ? 'light' : 'dark';

  return theme;
}

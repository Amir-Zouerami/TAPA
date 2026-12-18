import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import { useResolvedTheme as useResolvedColorScheme } from '@/shared/lib/useResolvedTheme';

/** Resolves the settings theme (including "system") to a syntax-highlighting theme name. */
export function useResolvedTheme(): 'lantern-light' | 'lantern-dark' {
  const theme = useWorkspaceStore((s) => s.snapshot?.settings.theme ?? 'dark');

  return useResolvedColorScheme(theme) === 'light'
    ? 'lantern-light'
    : 'lantern-dark';
}

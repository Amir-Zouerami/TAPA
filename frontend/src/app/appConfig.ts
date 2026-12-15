import type { SidebarSection } from '@/shared/stores/useWorkspaceStore';

export const WS_FALLBACK = {
  id: 'default',
  name: 'Default Workspace',
  color: '',
};

export interface NavEntry {
  id: SidebarSection;
  label: string;
  dotColor: string;
  commandId: string;
}

export const NAV_ITEMS: readonly NavEntry[] = [
  {
    id: 'collections',
    label: 'Collections',
    dotColor: 'var(--cl-accent)',
    commandId: 'nav_collections',
  },
  {
    id: 'realtime',
    label: 'Streams & Mock',
    dotColor: 'var(--cl-teal)',
    commandId: 'nav_realtime',
  },
  {
    id: 'environments',
    label: 'Environments',
    dotColor: 'var(--cl-ok)',
    commandId: 'nav_environments',
  },
  {
    id: 'history',
    label: 'History',
    dotColor: 'var(--cl-violet)',
    commandId: 'nav_history',
  },
  {
    id: 'integrations',
    label: 'OpenAPI & Sync',
    dotColor: 'var(--cl-rose)',
    commandId: 'nav_integrations',
  },
  {
    id: 'guide',
    label: 'Guide',
    dotColor: 'var(--cl-flame)',
    commandId: 'nav_guide',
  },
  {
    id: 'settings',
    label: 'Settings',
    dotColor: 'var(--cl-muted)',
    commandId: 'nav_settings',
  },
];

export function pageLabel(section: SidebarSection): string {
  return NAV_ITEMS.find((i) => i.id === section)?.label ?? 'Collections';
}

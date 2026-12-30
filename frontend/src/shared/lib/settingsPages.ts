export type SettingsPageId =
  | 'appearance'
  | 'requests'
  | 'workspace'
  | 'storage'
  | 'keybindings'
  | 'security'
  | 'agents'
  | 'help';

export interface SettingsPageMeta {
  id: SettingsPageId;
  label: string;
  eyebrow: string;
  description: string;
  /** Extra words the command palette matches, so "about" finds Help & about. */
  keywords: string;
}

/** Every page of Settings, in the order the navigation lists them. */
export const SETTINGS_PAGES: readonly SettingsPageMeta[] = [
  {
    id: 'appearance',
    label: 'Appearance',
    eyebrow: 'Settings',
    description: 'Theme, accent colour, and font sizes.',
    keywords: 'theme dark light system accent colour color font size editor',
  },
  {
    id: 'requests',
    label: 'Requests',
    eyebrow: 'Settings',
    description:
      'Default timeouts, redirects, TLS verification, proxy, and history cap.',
    keywords:
      'timeout redirects follow tls ssl verify certificate proxy bypass http',
  },
  {
    id: 'workspace',
    label: 'Workspace',
    eyebrow: 'Settings',
    description: 'Name and colour of the current workspace.',
    keywords:
      'profile project rename colour color new switch delete status bar',
  },
  {
    id: 'storage',
    label: 'Your data & storage',
    eyebrow: 'Settings',
    description:
      'Export, back up and restore your data, choose where it is stored, and set up encrypted BYOB sync.',
    keywords:
      'export import backup restore data secrets keychain tapa archive folder history sqlite postgresql postgres database sync byob max history storage',
  },
  {
    id: 'keybindings',
    label: 'Keyboard shortcuts',
    eyebrow: 'Settings',
    description: 'Customize VS Code-style chords across TAPA.',
    keywords: 'keys chords hotkeys bindings rebind keyboard',
  },
  {
    id: 'security',
    label: 'Security',
    eyebrow: 'Settings',
    description: 'How secrets and credentials are stored on this machine.',
    keywords: 'secrets keychain credentials passwords vault sandbox',
  },
  {
    id: 'agents',
    label: 'Agents (MCP)',
    eyebrow: 'Settings',
    description: 'What external agents may do in TAPA.',
    keywords: 'mcp ai assistants claude cursor cli permissions audit',
  },
  {
    id: 'help',
    label: 'Help & about',
    eyebrow: 'Support',
    description: 'Version, updates, documentation, and the guided tour.',
    keywords:
      'about version update updates upgrade release download tour guide documentation support',
  },
];

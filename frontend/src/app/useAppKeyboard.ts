import { useEffect } from 'react';

import type { Keybinding, Environment } from '@/shared/types/domain';
import type { SidebarSection } from '@/shared/stores/useWorkspaceStore';
import {
  resolveChord,
  matchesKeyChord,
  isEditableTarget,
  shouldSuppressBrowserDefault,
} from '@/shared/lib/keybindings';

interface UseAppKeyboardOptions {
  keybindings: Keybinding[];
  environments: Environment[];
  sidebarSection: SidebarSection;
  commandPaletteOpen: boolean;
  setCommandPaletteOpen: (open: boolean) => void;
  setShortcutsDialogOpen: (open: boolean) => void;
  goBackPage: () => void;
  jumpTab: (index: number) => void;
  setActiveEnvId: (envId: string) => void;
  runCommand: (commandId: string) => void;
}

const GLOBAL_COMMAND_IDS: string[] = [
  'nav_collections',
  'nav_realtime',
  'nav_environments',
  'manage_environments',
  'nav_history',
  'nav_integrations',
  'nav_guide',
  'nav_settings',
  'shortcuts_help',
  'toggle_zen',
  'toggle_theme',
  'export_environments',
  'select_environment',
  'switch_workspace',
  'focus_next_zone',
  'next_tab',
  'prev_tab',
  'reopen_tab',
];

/**
 * Registers the capture-phase keyboard, zoom-wheel, and context-menu handlers
 * so webview/browser defaults are suppressed and TAPA chords fire consistently.
 */
export function useAppKeyboard({
  keybindings,
  environments,
  sidebarSection,
  commandPaletteOpen,
  setCommandPaletteOpen,
  setShortcutsDialogOpen,
  goBackPage,
  jumpTab,
  setActiveEnvId,
  runCommand,
}: UseAppKeyboardOptions) {
  useEffect(() => {
    const chord = (id: string) => resolveChord(id, keybindings);
    const envs = environments.filter((e) => !e.isGlobal);

    let altAlone = false;

    const onKeyDown = (e: KeyboardEvent) => {
      // Settings is recording a new shortcut: the keys are its input, not commands.
      if (document.body.dataset.recordingShortcut) return;

      const inEditable = isEditableTarget(e.target);
      const inMonaco =
        e.target instanceof HTMLElement &&
        Boolean(e.target.closest('.monaco-editor'));

      if (shouldSuppressBrowserDefault(e, inMonaco, inEditable)) {
        e.preventDefault();
      }

      if (e.key === 'Alt' && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
        altAlone = !e.repeat;
        return;
      }
      altAlone = false;

      // Native <dialog> modals (save, collection settings, codegen) count too, so
      // Ctrl+W or Ctrl+S never act on the page behind an open dialog.
      const openDialog = document.querySelector(
        '[role="dialog"][aria-modal="true"], dialog[open]',
      );
      const isNonPaletteModal =
        openDialog !== null &&
        openDialog.getAttribute('aria-label') !== 'Command Palette' &&
        openDialog.getAttribute('aria-label') !== 'Keyboard shortcuts';

      if (matchesKeyChord(e, chord('command_palette'))) {
        if (isNonPaletteModal) return;
        e.preventDefault();
        e.stopPropagation();
        if (commandPaletteOpen) {
          setCommandPaletteOpen(false);
          goBackPage();
        } else {
          setShortcutsDialogOpen(false);
          setCommandPaletteOpen(true);
        }
        return;
      }

      if (matchesKeyChord(e, chord('command_palette_alt'))) {
        if (isNonPaletteModal) return;
        e.preventDefault();
        e.stopPropagation();
        setShortcutsDialogOpen(false);
        setCommandPaletteOpen(!commandPaletteOpen);
        return;
      }

      if (commandPaletteOpen || openDialog !== null) {
        return;
      }

      for (let i = 1; i <= 9; i++) {
        if (matchesKeyChord(e, `Alt+${String(i)}`)) {
          e.preventDefault();
          jumpTab(i - 1);
          return;
        }
      }

      for (let i = 1; i <= 9; i++) {
        if (matchesKeyChord(e, `Mod+Alt+${String(i)}`)) {
          e.preventDefault();
          const env = envs[i - 1];
          if (env) setActiveEnvId(env.id);
          return;
        }
      }

      for (const id of GLOBAL_COMMAND_IDS) {
        if (matchesKeyChord(e, chord(id))) {
          e.preventDefault();
          runCommand(id);
          return;
        }
      }

      if (matchesKeyChord(e, chord('new_tab')) && !inMonaco) {
        e.preventDefault();
        runCommand('new_tab');
      } else if (matchesKeyChord(e, chord('close_tab')) && !inMonaco) {
        // Works on every page: Settings and the rest close back to the workbench.
        e.preventDefault();
        runCommand('close_tab');
      } else if (sidebarSection === 'collections') {
        if (matchesKeyChord(e, chord('save_request'))) {
          e.preventDefault();
          runCommand('save_request');
        } else if (matchesKeyChord(e, chord('focus_url')) && !inMonaco) {
          e.preventDefault();
          runCommand('focus_url');
        } else if (matchesKeyChord(e, chord('format_body'))) {
          e.preventDefault();
          runCommand('format_body');
        } else if (matchesKeyChord(e, chord('send_request'))) {
          e.preventDefault();
          runCommand('send_request');
        }
      }
    };

    const onWheel = (e: WheelEvent) => {
      if (e.ctrlKey || e.metaKey) {
        e.preventDefault();
      }
    };

    const onContextMenu = (e: MouseEvent) => {
      if (isEditableTarget(e.target)) return;
      e.preventDefault();
    };

    const onKeyUp = (e: KeyboardEvent) => {
      if (altAlone && e.key === 'Alt' && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
        altAlone = false;
        e.preventDefault();
        window.dispatchEvent(new CustomEvent('tapa:toggle-menubar'));
      }
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    window.addEventListener('keyup', onKeyUp, { capture: true });
    window.addEventListener('wheel', onWheel, { passive: false, capture: true });
    window.addEventListener('contextmenu', onContextMenu, { capture: true });

    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
      window.removeEventListener('keyup', onKeyUp, { capture: true });
      window.removeEventListener('wheel', onWheel, { capture: true });
      window.removeEventListener('contextmenu', onContextMenu, {
        capture: true,
      });
    };
  }, [
    commandPaletteOpen,
    environments,
    goBackPage,
    jumpTab,
    keybindings,
    runCommand,
    setActiveEnvId,
    setCommandPaletteOpen,
    setShortcutsDialogOpen,
    sidebarSection,
  ]);
}

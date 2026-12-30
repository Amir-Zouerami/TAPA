import { SaveExampleDialog } from '@/features/workbench/SaveExampleDialog';
import { UnsavedSettingsDialog } from '@/features/settings/UnsavedSettingsDialog';

import { WelcomeTour } from './WelcomeTour';
import { CommandPalette } from './CommandPalette';
import { ShortcutsDialog } from './ShortcutsDialog';
import { ExportEnvDialog } from './ExportEnvDialog';
import { WorkspaceDialog } from './WorkspaceDialog';
import { SaveRequestDialog } from './SaveRequestDialog';

interface ToastState {
  text: string;
  tone: 'info' | 'success' | 'error';
}

interface AppOverlaysProps {
  toast: ToastState | null;
  onRunCommand: (commandId: string) => void;
}

/** Global toast banner, command palette, dialogs, and onboarding tour overlays. */
export function AppOverlays({ toast, onRunCommand }: AppOverlaysProps) {
  return (
    <>
      {toast && (
        <div
          className={`fixed right-4 bottom-9 z-50 rounded-xl border px-3.5 py-2 text-[12.5px] font-semibold shadow-popover ${
            toast.tone === 'error'
              ? 'border-danger/40 bg-danger-soft text-danger-ink'
              : toast.tone === 'success'
                ? 'border-ok/40 bg-ok-soft text-ok-ink'
                : 'border-line-strong bg-surface text-ink'
          }`}
        >
          {toast.text}
        </div>
      )}

      <CommandPalette onRunCommand={onRunCommand} />
      <ShortcutsDialog />
      <SaveRequestDialog />
      <SaveExampleDialog />
      <UnsavedSettingsDialog />
      <ExportEnvDialog />
      <WorkspaceDialog />
      <WelcomeTour />
    </>
  );
}

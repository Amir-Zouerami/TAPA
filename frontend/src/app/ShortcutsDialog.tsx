import { useEffect } from 'react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  formatChord,
  resolveChord,
  COMMAND_REGISTRY,
} from '@/shared/lib/keybindings';

/**
 * Keyboard shortcuts reference modal driven directly from the central
 * `COMMAND_REGISTRY` so displayed bindings never drift from actual handling.
 */
export function ShortcutsDialog() {
  const open = useWorkspaceStore((s) => s.shortcutsDialogOpen);
  const setOpen = useWorkspaceStore((s) => s.setShortcutsDialogOpen);
  const bindings = useWorkspaceStore((s) => s.snapshot?.settings.keybindings);

  useEffect(() => {
    if (!open) return;

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' || e.key === 'Enter') {
        e.preventDefault();
        e.stopPropagation();
        setOpen(false);
      }
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [open, setOpen]);

  if (!open) return null;

  const entries = COMMAND_REGISTRY.filter((c) => !c.hidden && c.defaultChord);

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Keyboard shortcuts"
      onClick={() => {
        setOpen(false);
      }}
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6"
    >
      <div
        onClick={(e) => {
          e.stopPropagation();
        }}
        className="w-full max-w-lg rounded-2xl border border-line-strong bg-surface p-6 shadow-modal"
      >
        <h2 className="text-lg font-extrabold tracking-tight text-ink">
          Keyboard shortcuts
        </h2>
        <p className="mt-1 text-[13px] text-muted">
          VS Code style. Open the command palette with{' '}
          <kbd className="cl-kbd">Ctrl K</kbd> or{' '}
          <kbd className="cl-kbd">Ctrl P</kbd> to run any command by name.
        </p>

        <div className="mt-4 max-h-[55vh] overflow-y-auto pr-1">
          <table className="w-full border-collapse">
            <tbody>
              {entries.map((cmd) => (
                <tr
                  key={cmd.id}
                  className="border-b border-line last:border-b-0"
                >
                  <td className="py-2 text-[13px] text-ink">{cmd.label}</td>
                  <td className="py-2 text-right">
                    <kbd className="cl-kbd">
                      {formatChord(resolveChord(cmd.id, bindings))}
                    </kbd>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="mt-5 flex justify-end">
          <button
            type="button"
            autoFocus
            onClick={() => {
              setOpen(false);
            }}
            className="h-9 rounded-[9px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-4 text-[13px] font-bold text-white"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}

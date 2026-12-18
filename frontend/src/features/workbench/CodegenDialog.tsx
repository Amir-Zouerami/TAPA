import { ModalDialog } from '@/shared/ui/ModalDialog';
import { CodeHighlight } from '@/shared/ui/CodeHighlight';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { CODEGEN_TARGETS } from './constants';
import { focusRing, buttonPrimary, buttonSecondary } from './styles';

interface CodegenDialogProps {
  target: string;
  snippet: string;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
  onSelectTarget: (target: string) => void;
  onClose: () => void;
}

/** Modal listing code generation targets with a highlighted, copyable snippet. */
export function CodegenDialog({
  target,
  snippet,
  theme,
  fontSize,
  onSelectTarget,
  onClose,
}: CodegenDialogProps) {
  const showToast = useWorkspaceStore((s) => s.showToast);
  const lang = CODEGEN_TARGETS.find((t) => t.id === target)?.lang ?? 'bash';

  const handleCopy = async () => {
    const ok = await copyTextToClipboard(snippet);

    showToast(
      ok ? 'Copied code snippet' : 'Clipboard copy failed',
      ok ? 'success' : 'error',
    );
  };

  return (
    <ModalDialog
      label="Generate Request Code"
      onClose={onClose}
      className="max-w-2xl"
    >
      <div className="flex max-h-[80vh] flex-col">
        <div className="flex items-center justify-between border-b border-line px-4 py-3">
          <span className="text-sm font-semibold text-ink">
            Generate Request Code
          </span>
          <button type="button" onClick={onClose} className={buttonSecondary}>
            Close
          </button>
        </div>

        <div
          role="group"
          aria-label="Code target"
          className="flex flex-wrap gap-1 border-b border-line px-4 py-2"
        >
          {CODEGEN_TARGETS.map((t) => (
            <button
              key={t.id}
              type="button"
              aria-pressed={target === t.id}
              onClick={() => {
                onSelectTarget(t.id);
              }}
              className={`rounded px-2.5 py-1 text-xs ${focusRing} ${
                target === t.id
                  ? 'bg-accent font-semibold text-on-accent'
                  : 'text-muted hover:bg-sunken'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>

        <div className="flex-1 overflow-auto p-4">
          <CodeHighlight
            code={snippet}
            lang={lang}
            theme={theme}
            fontSize={fontSize}
          />
        </div>

        <div className="flex justify-end border-t border-line px-4 py-2.5">
          <button
            type="button"
            onClick={() => {
              void handleCopy();
            }}
            className={buttonPrimary}
          >
            Copy Snippet
          </button>
        </div>
      </div>
    </ModalDialog>
  );
}

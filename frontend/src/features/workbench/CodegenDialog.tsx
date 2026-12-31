import { Chip, Button } from '@/shared/ui/Button';
import { DialogFrame } from '@/shared/ui/DialogFrame';
import { CodeHighlight } from '@/shared/ui/CodeHighlight';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { CODEGEN_TARGETS } from './constants';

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
    <DialogFrame
      label="Generate Request Code"
      onClose={onClose}
      className="max-w-2xl"
      bodyClassName="flex-1 overflow-auto p-4"
      footerClassName="flex justify-end border-t border-line px-4 py-2.5"
      header={
        <>
          <span className="text-sm font-semibold text-ink">
            Generate Request Code
          </span>
          <Button onClick={onClose} size="sm">
            Close
          </Button>
        </>
      }
      subheader={
        <div
          role="group"
          aria-label="Code target"
          className="flex flex-wrap gap-1 border-b border-line px-4 py-2"
        >
          {CODEGEN_TARGETS.map((t) => (
            <Chip
              key={t.id}
              onClick={() => {
                onSelectTarget(t.id);
              }}
              pressed={target === t.id}
            >
              {t.label}
            </Chip>
          ))}
        </div>
      }
      footer={
        <Button
          onClick={() => {
            void handleCopy();
          }}
          variant="primary"
        >
          Copy Snippet
        </Button>
      }
    >
      <CodeHighlight
        code={snippet}
        lang={lang}
        theme={theme}
        fontSize={fontSize}
      />
    </DialogFrame>
  );
}

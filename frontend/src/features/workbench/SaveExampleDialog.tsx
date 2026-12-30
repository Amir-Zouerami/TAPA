import { useMemo, useState } from 'react';

import { btn } from '@/shared/ui/buttonStyles';
import { errorMessage } from '@/shared/lib/errors';
import { ModalDialog } from '@/shared/ui/ModalDialog';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  suggestExampleName,
  buildExampleSnapshot,
} from '@/shared/lib/exampleSnapshot';

import { toneText } from './styles';
import { statusTone } from './statusTone';
import { useExamplePromptStore } from './examplePromptStore';

/** Asks what to call the example being saved, then stores the whole exchange. */
export function SaveExampleDialog() {
  const pending = useExamplePromptStore((s) => s.pending);
  if (!pending) return null;

  return (
    <SaveExampleForm
      key={`${pending.requestId}:${pending.result.executedAt}`}
      {...pending}
    />
  );
}

function SaveExampleForm({
  result,
  requestId,
}: {
  result: ExecutionResult;
  requestId: string;
}) {
  const close = useExamplePromptStore((s) => s.close);
  const transport = useWorkspaceStore((s) => s.transport);
  const refreshSnapshot = useWorkspaceStore((s) => s.refreshSnapshot);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const examples = useWorkspaceStore((s) => s.snapshot?.examples);
  const taken = useMemo(
    () =>
      (examples ?? [])
        .filter((e) => e.requestId === requestId)
        .map((e) => e.name),
    [examples, requestId],
  );

  const [name, setName] = useState(() => suggestExampleName(result, taken));
  const [busy, setBusy] = useState(false);
  const duplicate = taken.includes(name.trim());

  const save = async () => {
    if (!transport || busy || name.trim() === '') return;

    setBusy(true);
    try {
      await transport.saveExample(
        buildExampleSnapshot(result, requestId, name),
      );
      await refreshSnapshot();
      showToast(`Saved example “${name.trim()}”`, 'success');
      close();
    } catch (err) {
      showToast(errorMessage(err, 'Failed to save example'), 'error');
      setBusy(false);
    }
  };

  const request = result.wireAudit;

  return (
    <ModalDialog label="Save example" onClose={close} className="max-w-md">
      <div className="flex flex-col gap-5 p-6">
        <div>
          <h2 className="text-[18px] font-extrabold tracking-tight text-ink">
            Save example
          </h2>
          <p className="mt-1 text-[13px] text-muted">
            Keeps this exact request and response: status, headers, cookies and
            body as they are now.
          </p>
        </div>

        <label className="flex flex-col gap-1.5">
          <span className="text-[12.5px] font-semibold text-muted">Name</span>
          <input
            type="text"
            autoFocus
            value={name}
            onFocus={(e) => {
              e.currentTarget.select();
            }}
            onChange={(e) => {
              setName(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault();
                void save();
              }
            }}
            className="h-9 rounded-lg border border-transparent bg-sunken px-3 text-[13.5px] text-ink outline-none focus:border-accent/60"
          />
          {duplicate && (
            <span className="text-[12px] text-warn-ink">
              An example with this name already exists for this request.
            </span>
          )}
        </label>

        <div className="rounded-lg bg-sunken px-3.5 py-3 text-[12.5px] text-muted">
          <div className="flex items-center gap-2">
            <span
              className={`font-mono font-bold ${toneText[statusTone(result.statusCode)]}`}
            >
              {result.statusCode} {result.statusText.replace(/^\d+\s*/, '')}
            </span>
            <span>·</span>
            <span>{(result.sizeBytes / 1024).toFixed(1)} KB</span>
            <span>·</span>
            <span>{Math.round(result.timing.totalMs)} ms</span>
          </div>
          <div
            className="mt-1 truncate font-mono text-[12px]"
            title={request.url}
          >
            {request.method} {request.url}
          </div>
        </div>

        <div className="flex justify-end gap-2.5">
          <button type="button" onClick={close} className={btn.secondary}>
            Cancel
          </button>
          <button
            type="button"
            disabled={busy || name.trim() === ''}
            onClick={() => {
              void save();
            }}
            className={btn.primary}
          >
            Save example
          </button>
        </div>
      </div>
    </ModalDialog>
  );
}

import { useState } from 'react';

import { errorMessage } from '@/shared/lib/errors';
import type { SchematicaNote } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { toneText, fieldClass, buttonPrimary, buttonSecondary } from './styles';

interface SchematicaNotesProps {
  collectionId: string;
  requestId: string;
}

/** Endpoint notes thread for a Schematica-linked request; owns its own calls. */
export function SchematicaNotes({
  collectionId,
  requestId,
}: SchematicaNotesProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [notes, setNotes] = useState<SchematicaNote[] | null>(null);
  const [input, setInput] = useState('');

  const handleLoad = async () => {
    if (!transport) return;

    try {
      setNotes(await transport.listSchematicaNotes(collectionId, requestId));
    } catch (err) {
      showToast(errorMessage(err, 'Failed loading Schematica notes'), 'error');
    }
  };

  const handlePost = async () => {
    const body = input.trim();

    if (!transport || !body) return;

    try {
      const created = await transport.postSchematicaNote(
        collectionId,
        requestId,
        body,
      );

      setNotes((prev) => [...(prev ?? []), created]);
      setInput('');
      showToast('Posted note to Schematica', 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed posting Schematica note'), 'error');
    }
  };

  return (
    <div className="mt-4 flex flex-col gap-2 border-t border-line pt-4">
      <div className="flex items-center justify-between">
        <span className="font-semibold text-ink">
          Schematica Endpoint Notes
        </span>
        <button
          type="button"
          onClick={() => {
            void handleLoad();
          }}
          className={buttonSecondary}
        >
          Refresh Notes
        </button>
      </div>

      {notes?.map((n) => (
        <div
          key={n.id}
          className="rounded border border-line bg-canvas p-2"
        >
          <div className={`text-[11px] font-semibold ${toneText.warn}`}>
            {n.author}
          </div>
          <div className="mt-0.5 text-ink">{n.body}</div>
        </div>
      ))}

      <div className="flex gap-2">
        <input
          type="text"
          value={input}
          onChange={(e) => {
            setInput(e.target.value);
          }}
          aria-label="Schematica note"
          placeholder="Add markdown note (@mention) to Schematica..."
          className={`flex-1 ${fieldClass}`}
        />
        <button
          type="button"
          onClick={() => {
            void handlePost();
          }}
          className={buttonPrimary}
        >
          Post
        </button>
      </div>
    </div>
  );
}

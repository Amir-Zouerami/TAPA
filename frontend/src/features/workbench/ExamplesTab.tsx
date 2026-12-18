import { Trash2, UploadCloud } from 'lucide-react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { statusTone } from './statusTone';
import { SchematicaNotes } from './SchematicaNotes';
import { useExamplesActions } from './useExamplesActions';
import { toneText, focusRing, buttonSecondary } from './styles';

interface ExamplesTabProps {
  requestId: string;
  collectionId: string;
}

/** Saved response examples for the request, with delete and Schematica push. */
export function ExamplesTab({ requestId, collectionId }: ExamplesTabProps) {
  const allExamples = useWorkspaceStore((s) => s.snapshot?.examples);
  const linked = useWorkspaceStore((s) =>
    Boolean(
      s.snapshot?.collections.find((c) => c.id === collectionId)
        ?.schematicaProjectId,
    ),
  );
  const examples = allExamples?.filter((ex) => ex.requestId === requestId);
  const { busy, deleteExample, pushExample } = useExamplesActions(
    requestId,
    collectionId,
  );

  return (
    <div className="flex flex-col gap-2 p-4 text-xs">
      {!examples || examples.length === 0 ? (
        <div className="text-subtle">
          No saved examples for this request yet.
        </div>
      ) : (
        examples.map((ex) => (
          <div
            key={ex.id}
            className="rounded border border-line bg-canvas p-3"
          >
            <div className="mb-1 flex items-center justify-between gap-2">
              <span className="font-semibold text-ink">{ex.name}</span>

              <div className="flex items-center gap-2">
                <span
                  className={`font-mono ${toneText[statusTone(ex.statusCode)]}`}
                >
                  HTTP {ex.statusCode}
                </span>

                {linked && (
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                      void pushExample(ex.id);
                    }}
                    className={buttonSecondary}
                    title="Push scrubbed example to Schematica"
                  >
                    <UploadCloud className="h-3 w-3" />
                    Push
                  </button>
                )}

                <button
                  type="button"
                  disabled={busy}
                  onClick={() => {
                    void deleteExample(ex.id);
                  }}
                  aria-label={`Delete example ${ex.name}`}
                  className={`rounded p-1 text-subtle hover:text-danger-ink ${focusRing}`}
                  title="Delete Example"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>

            <pre className="max-h-40 overflow-auto font-mono text-[11px] text-muted">
              {ex.body}
            </pre>
          </div>
        ))
      )}

      {linked && (
        <SchematicaNotes collectionId={collectionId} requestId={requestId} />
      )}
    </div>
  );
}

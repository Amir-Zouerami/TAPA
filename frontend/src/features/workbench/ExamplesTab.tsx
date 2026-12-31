import { Trash2, UploadCloud } from 'lucide-react';

import { toneText } from '@/shared/ui/toneStyles';
import { EmptyState } from '@/shared/ui/EmptyState';
import { Button, ActionButton } from '@/shared/ui/Button';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { statusTone } from './statusTone';
import { SchematicaNotes } from './SchematicaNotes';
import { useExamplesActions } from './useExamplesActions';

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
        <EmptyState variant="inline">
          No saved examples for this request yet.
        </EmptyState>
      ) : (
        examples.map((ex) => (
          <div key={ex.id} className="rounded border border-line bg-canvas p-3">
            <div className="mb-1 flex items-center justify-between gap-2">
              <span className="font-semibold text-ink">{ex.name}</span>

              <div className="flex items-center gap-2">
                <span
                  className={`font-mono ${toneText[statusTone(ex.statusCode)]}`}
                >
                  HTTP {ex.statusCode}
                </span>

                {linked && (
                  <Button
                    disabled={busy}
                    leadingIcon={<UploadCloud className="h-3 w-3" />}
                    onClick={() => {
                      void pushExample(ex.id);
                    }}
                    size="sm"
                    title="Push scrubbed example to Schematica"
                  >
                    Push
                  </Button>
                )}

                <ActionButton
                  disabled={busy}
                  onClick={() => {
                    void deleteExample(ex.id);
                  }}
                  aria-label={`Delete example ${ex.name}`}
                  className={`rounded p-1 text-subtle hover:text-danger-ink ${focusRing}`}
                  title="Delete Example"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </ActionButton>
              </div>
            </div>

            <div className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11.5px] text-muted">
              {ex.statusText && (
                <span>{ex.statusText.replace(/^\d+\s*/, '')}</span>
              )}
              {ex.contentType && <span>· {ex.contentType}</span>}
              {ex.sizeBytes !== undefined && ex.sizeBytes > 0 && (
                <span>· {(ex.sizeBytes / 1024).toFixed(1)} KB</span>
              )}
              {ex.durationMs !== undefined && ex.durationMs > 0 && (
                <span>· {Math.round(ex.durationMs)} ms</span>
              )}
              <span>· saved {new Date(ex.createdAt).toLocaleString()}</span>
            </div>

            {ex.request && (
              <details className="mb-2">
                <summary className="cursor-pointer text-[12px] font-semibold text-muted hover:text-ink">
                  Request: {ex.request.method} {ex.request.url}
                </summary>
                <pre className="mt-1 max-h-32 overflow-auto font-mono text-[11px] text-muted">
                  {ex.request.headers
                    .map((h) => `${h.key}: ${h.value}\n`)
                    .join('')}
                  {ex.request.body ? `\n${ex.request.body}` : ''}
                </pre>
              </details>
            )}

            {ex.headers.length > 0 && (
              <details className="mb-2">
                <summary className="cursor-pointer text-[12px] font-semibold text-muted hover:text-ink">
                  Response headers ({ex.headers.length})
                </summary>
                <pre className="mt-1 max-h-32 overflow-auto font-mono text-[11px] text-muted">
                  {ex.headers.map((h) => `${h.key}: ${h.value}\n`).join('')}
                </pre>
              </details>
            )}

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

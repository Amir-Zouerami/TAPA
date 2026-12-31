import { Input } from '@/shared/ui/Input';
import { errorMessage } from '@/shared/lib/errors';
import type { HttpRequest } from '@/shared/types/domain';
import { Button, ActionButton } from '@/shared/ui/Button';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';
import { LazyCodeEditor } from '@/shared/ui/LazyCodeEditor';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { BODY_FORMATS } from './constants';
import { GraphQLBodyEditor } from './GraphQLBodyEditor';
import { rowsToFormFields, formFieldsToRows } from './formData';

interface BodyTabProps {
  request: HttpRequest;
  tabId: string;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

/** Body format switcher and the editor matching the chosen format. */
export function BodyTab({ request, tabId, theme, fontSize }: BodyTabProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const format = request.bodyFormat;

  const handleFormat = async () => {
    if (!transport) return;

    try {
      const formatted = await transport.prettyFormatJson(request.body);

      updateActiveRequest((prev) => ({ ...prev, body: formatted }));
    } catch (err) {
      showToast(errorMessage(err, 'Body is not valid JSON'), 'error');
    }
  };

  return (
    <div className="flex h-full flex-col gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div
          role="group"
          aria-label="Body format"
          className="flex flex-wrap items-center gap-1"
        >
          {BODY_FORMATS.map((fmt) => (
            <ActionButton
              key={fmt}
              aria-pressed={format === fmt}
              onClick={() => {
                updateActiveRequest((prev) => ({ ...prev, bodyFormat: fmt }));
              }}
              className={`rounded px-2 py-1 text-[11px] ${focusRing} ${
                format === fmt
                  ? 'bg-accent/15 font-semibold text-accent'
                  : 'text-subtle hover:text-ink'
              }`}
            >
              {fmt}
            </ActionButton>
          ))}
        </div>

        {format === 'json' && (
          <Button
            onClick={() => {
              void handleFormat();
            }}
            size="sm"
          >
            Format JSON
          </Button>
        )}
      </div>

      {format === 'none' && (
        <div className="py-8 text-center text-[13px] text-muted">
          This request has no body payload.
        </div>
      )}

      {(format === 'json' || format === 'xml' || format === 'raw') && (
        <div className="min-h-[260px] flex-1 overflow-hidden rounded border border-line">
          <LazyCodeEditor
            path={`tapa://req/${request.id}/body.${format}`}
            value={request.body}
            language={format === 'raw' ? 'plaintext' : format}
            theme={theme}
            fontSize={fontSize}
            onChange={(val) => {
              updateActiveRequest((prev) => ({ ...prev, body: val }));
            }}
          />
        </div>
      )}

      {format === 'graphql' && (
        <GraphQLBodyEditor
          request={request}
          tabId={tabId}
          theme={theme}
          fontSize={fontSize}
        />
      )}

      {(format === 'x-www-form-urlencoded' || format === 'form-data') && (
        <KeyValueTable
          rows={formFieldsToRows(request.formData)}
          onChange={(rows) => {
            updateActiveRequest((prev) => ({
              ...prev,
              formData: rowsToFormFields(rows, prev.formData),
            }));
          }}
          emptyLabel="No form fields"
          collectionId={request.collectionId}
        />
      )}

      {format === 'binary' && (
        <Input
          variant="workbench"
          type="text"
          value={request.binaryFilePath ?? ''}
          onChange={(e) => {
            updateActiveRequest((prev) => ({
              ...prev,
              binaryFilePath: e.target.value,
            }));
          }}
          aria-label="Binary file path"
          placeholder="/absolute/path/to/payload.bin"
        />
      )}
    </div>
  );
}

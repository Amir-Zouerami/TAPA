import { Copy, Filter, Search } from 'lucide-react';

import { Input } from '@/shared/ui/Input';
import { Banner } from '@/shared/ui/Banner';
import { toneText } from '@/shared/ui/toneStyles';
import type { TapaCodeLang } from '@/shared/lib/shiki';
import { JsonTreeView } from '@/shared/ui/JsonTreeView';
import { CodeHighlight } from '@/shared/ui/CodeHighlight';
import { JsonVisualizer } from '@/shared/ui/JsonVisualizer';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import type { ExecutionResult } from '@/shared/types/domain';
import { Chip, Button, ActionButton } from '@/shared/ui/Button';
import { FOCUS_RING as focusRing } from '@/shared/ui/focusRing';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { useJqFilter } from './useJqFilter';
import { tryPrettyJson } from './prettyJson';
import { withPreviewCsp } from './htmlPreview';
import { INLINE_BODY_LIMIT_LABEL } from './constants';
import { ResponsePanelLoading } from './ResponseLoading';
import { VirtualizedRawText } from './VirtualizedRawText';
import { useResponseContextMenu } from './useResponseContextMenu';
import {
  useInspectorUi,
  useInspectorTabUi,
  type BodyViewMode,
} from './inspectorUiStore';

const BODY_MODES: readonly BodyViewMode[] = [
  'pretty',
  'raw',
  'tree',
  'visual',
  'hex',
  'preview',
];

function detectLanguage(contentType: string): TapaCodeLang {
  const ct = contentType.toLowerCase();

  if (ct.includes('json')) return 'json';
  if (ct.includes('html')) return 'html';
  if (ct.includes('xml')) return 'xml';

  return 'bash';
}

interface ResponseBodyViewProps {
  tabId: string;
  result: ExecutionResult;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

/** Body tab: view-mode switcher, jq filter bar and the rendered body. */
export function ResponseBodyView({
  tabId,
  result,
  theme,
  fontSize,
}: ResponseBodyViewProps) {
  const showToast = useWorkspaceStore((s) => s.showToast);
  const ui = useInspectorTabUi(tabId);
  const patch = useInspectorUi((s) => s.patch);
  const jq = useJqFilter(tabId, result);
  const bodyMode = ui.bodyMode;
  // A filter is set and has not answered for this response yet: show placeholders, not the unfiltered body.
  const showBody = !jq.pending;
  const displayBody = jq.filteredBody ?? result.body;
  const language = detectLanguage(result.contentType);
  const prettyBody =
    language === 'json' && bodyMode === 'pretty'
      ? tryPrettyJson(displayBody)
      : displayBody;
  const fillsHeight = bodyMode === 'tree' || bodyMode === 'raw';

  const { onContextMenu, overlay } = useResponseContextMenu(result, prettyBody);

  const notify = (msg: string) => {
    showToast(msg, 'info');
  };

  const handleCopy = async () => {
    const ok = await copyTextToClipboard(prettyBody);

    notify(ok ? 'Copied response body' : 'Clipboard copy failed');
  };

  return (
    <>
      <div className="flex items-center justify-end gap-1 border-b border-line px-3 py-1">
        <div role="group" aria-label="Body view" className="flex gap-1">
          {BODY_MODES.map((mode) => (
            <Chip
              key={mode}
              className="capitalize"
              onClick={() => {
                patch(tabId, { bodyMode: mode });
              }}
              pressed={bodyMode === mode}
            >
              {mode}
            </Chip>
          ))}
        </div>

        <Button
          className="ml-1"
          leadingIcon={<Copy className="h-3 w-3" />}
          onClick={() => {
            void handleCopy();
          }}
          size="sm"
          title="Copy Response Body"
        >
          Copy
        </Button>
      </div>

      <div className="flex items-center gap-2 border-b border-line bg-canvas px-3 py-1.5">
        <Filter className="h-3.5 w-3.5 text-subtle" aria-hidden="true" />
        <Input
          variant="bare"
          type="text"
          value={jq.expr}
          onChange={(e) => {
            jq.setExpr(e.target.value);
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') void jq.run();
          }}
          aria-label="jq filter expression"
          placeholder="jq filter (e.g. .items[0].name), press Enter"
          className={`flex-1 rounded bg-transparent font-mono text-xs text-ink outline-none ${focusRing}`}
        />
        <Button
          leadingIcon={<Search className="h-3 w-3" />}
          onClick={() => {
            void jq.run();
          }}
          size="sm"
          title={
            result.bodyTruncated
              ? 'Runs against the complete response body held by the app'
              : undefined
          }
        >
          Filter
        </Button>
        {jq.filteredBody !== null && (
          <ActionButton
            onClick={jq.reset}
            className={`text-[11px] hover:underline ${toneText.warn} ${focusRing}`}
          >
            Reset
          </ActionButton>
        )}
        {jq.error && (
          <span role="alert" className={`text-[11px] ${toneText.danger}`}>
            {jq.error}
          </span>
        )}
      </div>

      <div
        onContextMenu={onContextMenu}
        className={`flex-1 ${fillsHeight ? 'flex min-h-0 flex-col overflow-hidden' : 'overflow-auto'}`}
      >
        <div
          className={
            fillsHeight ? 'flex min-h-0 flex-1 flex-col p-2' : 'h-full p-2'
          }
        >
          {result.bodyTruncated && (
            <Banner
              tone="warn"
              density="compactLg"
              className="mb-2 shrink-0"
            >
              Large payload ({(result.sizeBytes / 1024 / 1024).toFixed(2)} MB):
              only the first {INLINE_BODY_LIMIT_LABEL} is shown. The jq filter
              runs on the complete body. If it reports the body is no longer
              cached, send the request again.
            </Banner>
          )}

          {!showBody && <ResponsePanelLoading />}

          {showBody && bodyMode === 'pretty' && (
            <CodeHighlight
              code={prettyBody}
              lang={language}
              theme={theme}
              fontSize={fontSize}
            />
          )}

          {showBody && bodyMode === 'raw' && (
            <div className="min-h-0 flex-1 overflow-auto">
              <VirtualizedRawText text={displayBody} fontSize={fontSize} />
            </div>
          )}

          {showBody && bodyMode === 'tree' && (
            <div className="min-h-0 flex-1 overflow-hidden">
              <JsonTreeView rawJson={displayBody} onCopy={notify} />
            </div>
          )}

          {bodyMode === 'visual' && <JsonVisualizer rawJson={displayBody} />}

          {showBody && bodyMode === 'hex' && (
            <pre className="font-mono text-xs text-muted">
              {result.bodyHexPreview ||
                'Hex preview available for binary payloads.'}
            </pre>
          )}

          {showBody && bodyMode === 'preview' && (
            <iframe
              title="Response HTML Preview"
              sandbox=""
              srcDoc={withPreviewCsp(displayBody)}
              className="h-full min-h-[260px] w-full rounded border border-line bg-white"
            />
          )}
        </div>
      </div>
      {overlay}
    </>
  );
}

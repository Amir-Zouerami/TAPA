import { TappyMascot } from '@/shared/ui/TappyMascot';
import type { ExecutionResult } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { toneBox } from './styles';
import { TestsTab } from './TestsTab';
import { ExamplesTab } from './ExamplesTab';
import { WaterfallTab } from './WaterfallTab';
import { WireAuditTab } from './WireAuditTab';
import { Tabs, tabId, panelId } from './Tabs';
import { ResponseBodyView } from './ResponseBodyView';
import { ResponseMetricsBar } from './ResponseMetricsBar';
import { ResponseHeadersTab } from './ResponseHeadersTab';
import { ResponseBodyLoading, ResponsePanelLoading } from './ResponseLoading';
import {
  useInspectorUi,
  type ResponseTab,
  useInspectorTabUi,
} from './inspectorUiStore';

const ID_PREFIX = 'response-inspector';

interface ResponseInspectorProps {
  tabId: string;
  requestId: string;
  collectionId: string;
  method?: string;
  result: ExecutionResult | null;
  executing: boolean;
  error: string | null;
  theme: 'lantern-light' | 'lantern-dark';
  fontSize: number;
}

/**
 * Response Inspector: inline metrics, timing waterfall, highlighted body with
 * Go-backed jq filtering, wire audit, test assertions and saved examples.
 * Its view state lives in a per-tab store so it survives request tab switches.
 */
export function ResponseInspector({
  tabId: requestTabId,
  requestId,
  collectionId,
  method,
  result,
  executing,
  error,
  theme,
  fontSize,
}: ResponseInspectorProps) {
  const ui = useInspectorTabUi(requestTabId);
  const patch = useInspectorUi((s) => s.patch);
  const exampleCount = useWorkspaceStore(
    (s) =>
      s.snapshot?.examples.filter((ex) => ex.requestId === requestId).length ??
      0,
  );

  if (error && !executing) {
    return (
      <div
        role="alert"
        className={`m-4 rounded-lg border p-4 text-xs ${toneBox.danger}`}
      >
        <div className="flex items-start gap-3">
          <TappyMascot mood="error" className="h-12 w-12 shrink-0" />
          <div>
            <div className="font-semibold">Request Failed</div>
            <div className="mt-1 font-mono">{error}</div>
          </div>
        </div>
      </div>
    );
  }

  if (!result && !executing) {
    return (
      <div className="flex h-full flex-col items-center justify-center gap-1.5 text-center text-xs text-subtle">
        <span>
          Send a request to inspect status, timing waterfall, and wire audit
        </span>
        <span className="font-mono text-[11px] opacity-75">
          Shortcut: Ctrl/Cmd + Enter
        </span>
      </div>
    );
  }

  const tabs: readonly { id: ResponseTab; label: string }[] = [
    { id: 'body', label: 'Body' },
    { id: 'waterfall', label: 'Waterfall' },
    {
      id: 'headers',
      label:
        executing || !result
          ? 'Headers'
          : `Headers (${String(result.headers.length)})`,
    },
    { id: 'audit', label: 'Wire Audit' },
    {
      id: 'tests',
      label:
        executing || !result
          ? 'Tests'
          : `Tests (${String(result.scriptOutput.assertions.length)})`,
    },
    { id: 'examples', label: `Examples (${String(exampleCount)})` },
  ];

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <ResponseMetricsBar
        result={executing ? null : result}
        loading={executing}
        hadTests={(result?.scriptOutput.assertions.length ?? 0) > 0}
        requestId={requestId}
        collectionId={collectionId}
      />

      {!executing &&
        result &&
        method === 'QUERY' &&
        (result.statusCode === 405 || result.statusCode === 501) && (
          <div className="mx-5 mb-2 rounded-md border-l-[3px] border-warn bg-warn-soft px-3 py-2 text-[12px] text-warn-ink">
            This server returned {result.statusCode} for HTTP QUERY (RFC 10008).
            It may not support QUERY requests yet.
          </div>
        )}

      <Tabs
        tabs={tabs}
        value={ui.tab}
        onChange={(tab) => {
          patch(requestTabId, { tab });
        }}
        label="Response sections"
        idPrefix={ID_PREFIX}
        className="px-5"
      />

      <div
        role="tabpanel"
        id={panelId(ID_PREFIX)}
        aria-labelledby={tabId(ID_PREFIX, ui.tab)}
        className="flex min-h-0 flex-1 flex-col overflow-auto"
      >
        {ui.tab === 'examples' && (
          <ExamplesTab requestId={requestId} collectionId={collectionId} />
        )}

        {ui.tab !== 'examples' && (executing || !result) && (
          <>
            {ui.tab === 'body' ? (
              <ResponseBodyLoading tabId={requestTabId} />
            ) : (
              <ResponsePanelLoading />
            )}
          </>
        )}

        {!executing && result && (
          <>
            {ui.tab === 'body' && (
              <ResponseBodyView
                tabId={requestTabId}
                result={result}
                theme={theme}
                fontSize={fontSize}
              />
            )}

            {ui.tab === 'waterfall' && <WaterfallTab result={result} />}

            {ui.tab === 'headers' && <ResponseHeadersTab result={result} />}

            {ui.tab === 'audit' && <WireAuditTab result={result} />}

            {ui.tab === 'tests' && <TestsTab result={result} />}
          </>
        )}
      </div>
    </div>
  );
}

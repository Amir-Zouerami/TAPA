import type { ClipboardEvent } from 'react';
import { Play, Save, Copy, Code2, Square, BookmarkPlus } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { VariableInput } from '@/shared/ui/VariableInput';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { detectPathParams, syncUrlToQueryParams } from '@/shared/lib/urlParams';
import {
  type OpenTab,
  useWorkspaceStore,
} from '@/shared/stores/useWorkspaceStore';

import { HTTP_METHODS } from './constants';
import { looksLikeCurl } from './curlPaste';
import { useExamplesActions } from './useExamplesActions';
import {
  focusRing,
  buttonDanger,
  buttonPrimary,
  buttonSecondary,
} from './styles';

const METHOD_COLORS: Record<string, string> = {
  GET: 'var(--cl-method-get)',
  QUERY: 'var(--cl-method-query)',
  POST: 'var(--cl-method-post)',
  PUT: 'var(--cl-method-put)',
  PATCH: 'var(--cl-method-patch)',
  DELETE: 'var(--cl-method-delete)',
  OPTIONS: 'var(--cl-muted)',
  HEAD: 'var(--cl-muted)',
};

interface RequestUrlBarProps {
  tab: OpenTab;
  narrowViewport: boolean;
  splitOrientation: 'horizontal' | 'vertical';
  onToggleSplit: () => void;
  onInspectVars: () => void;
  onOpenCodegen: () => void;
}

/** Request breadcrumb eyebrow, title, actions, method, URL, and send/cancel. */
export function RequestUrlBar({
  tab,
  onOpenCodegen,
}: RequestUrlBarProps) {
  const snapshot = useWorkspaceStore((s) => s.snapshot);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const transport = useWorkspaceStore((s) => s.transport);
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);
  const updateTabRequest = useWorkspaceStore((s) => s.updateTabRequest);
  const saveActiveRequest = useWorkspaceStore((s) => s.saveActiveRequest);
  const executeActiveRequest = useWorkspaceStore((s) => s.executeActiveRequest);
  const cancelActiveExecution = useWorkspaceStore(
    (s) => s.cancelActiveExecution,
  );
  const showToast = useWorkspaceStore((s) => s.showToast);
  const { request } = tab;
  const { busy: savingExample, saveExample } = useExamplesActions(
    request.id,
    request.collectionId,
  );

  const collectionName =
    snapshot?.collections.find((c) => c.id === request.collectionId)?.name ??
    'Requests';
  const folderName = request.folderId
    ? snapshot?.folders.find((f) => f.id === request.folderId)?.name
    : undefined;
  const eyebrow = folderName
    ? `${collectionName} / ${folderName}`
    : collectionName;

  const handleCopyCurl = async () => {
    if (!transport) return;

    try {
      const curl = await transport.generateCode('curl', request, activeEnvId);
      const ok = await copyTextToClipboard(curl);
      showToast(
        ok ? 'Copied cURL command' : 'Could not copy to clipboard',
        ok ? 'success' : 'error',
      );
    } catch (err) {
      showToast(errorMessage(err, 'Failed to generate cURL'), 'error');
    }
  };

  const handleUrlChange = (nextUrl: string) => {
    updateActiveRequest((prev) => ({
      ...prev,
      url: nextUrl,
      queryParams: syncUrlToQueryParams(nextUrl, prev.queryParams),
      pathParams: detectPathParams(nextUrl, prev.pathParams),
    }));
  };

  const handleUrlPaste = (e: ClipboardEvent<HTMLInputElement>) => {
    const pasted = e.clipboardData.getData('text');

    if (!transport || !looksLikeCurl(pasted)) return;

    e.preventDefault();

    const originTabId = tab.id;

    void transport
      .importCurl(pasted)
      .then((imported) => {
        updateTabRequest(originTabId, (prev) => ({
          ...prev,
          method: imported.method,
          url: imported.url,
          queryParams: syncUrlToQueryParams(imported.url, prev.queryParams),
          pathParams: detectPathParams(imported.url, prev.pathParams),
          headers:
            imported.headers.length > 0 ? imported.headers : prev.headers,
          bodyFormat: imported.bodyFormat,
          body: imported.body,
        }));
        showToast('Parsed pasted cURL command', 'success');
      })
      .catch((err: unknown) => {
        // The URL is left untouched so a malformed command is never dumped into it.
        showToast(errorMessage(err, 'Could not parse cURL command'), 'error');
      });
  };

  return (
    <div className="flex flex-col gap-3 px-[26px] pt-5 pb-4">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <span className="block text-[11px] font-bold tracking-[0.09em] text-accent uppercase">
            {eyebrow}
          </span>
          <div className="mt-0.5 flex flex-wrap items-center gap-2">
            <input
              type="text"
              value={request.name}
              onChange={(e) => {
                updateActiveRequest((prev) => ({
                  ...prev,
                  name: e.target.value,
                }));
              }}
              aria-label="Request Name"
              className={`w-full min-w-0 truncate rounded-md border border-transparent bg-transparent px-1 py-0.5 text-[24px] leading-tight font-extrabold tracking-[-0.025em] text-ink outline-none hover:bg-sunken/60 focus:bg-sunken sm:w-auto sm:min-w-[260px] ${focusRing}`}
            />

            {request.lifecycleStatus === 'Deprecated' && (
              <span className="rounded-md bg-warn-soft px-2 py-0.5 text-[11px] font-semibold text-warn-ink">
                Deprecated Endpoint
              </span>
            )}
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <button
            type="button"
            onClick={onOpenCodegen}
            className={buttonSecondary}
            aria-label="Generate code"
          >
            <Code2 className="h-3.5 w-3.5" />
            <span>Generate code</span>
          </button>

          <button
            type="button"
            onClick={() => {
              void handleCopyCurl();
            }}
            className={buttonSecondary}
            aria-label="Copy cURL"
          >
            <Copy className="h-3.5 w-3.5" />
            <span>Copy cURL</span>
          </button>

          <button
            type="button"
            disabled={!tab.result || savingExample}
            title={
              tab.result
                ? 'Save this response as an example'
                : 'Send the request first to save an example'
            }
            onClick={() => {
              if (tab.result) void saveExample(tab.result);
            }}
            className={buttonSecondary}
            aria-label="Save example"
          >
            <BookmarkPlus className="h-3.5 w-3.5" />
            <span>Save example</span>
          </button>

          <button
            type="button"
            onClick={() => {
              void saveActiveRequest();
            }}
            className={buttonSecondary}
            aria-label="Save request"
          >
            <Save className="h-3.5 w-3.5" />
            <span>Save</span>
          </button>
        </div>
      </div>

      <div
        data-tour="urlbar"
        className="flex items-center gap-2 rounded-xl p-1 transition-[box-shadow,background] duration-150 focus-within:bg-[color-mix(in_srgb,var(--cl-accent)_7%,transparent)] focus-within:shadow-[0_0_0_2px_color-mix(in_srgb,var(--cl-accent)_60%,transparent)]"
      >
        <CustomSelect
          ariaLabel="HTTP Method"
          value={request.method}
          options={HTTP_METHODS.map((m) => ({
            value: m,
            label: m,
            color: METHOD_COLORS[m],
            mono: true,
          }))}
          onChange={(method) => {
            updateActiveRequest((prev) => ({ ...prev, method }));
          }}
          className="w-[116px] shrink-0"
          menuMinWidth="150px"
        />

        <VariableInput
          id="tapa-url-input"
          value={request.url}
          collectionId={request.collectionId}
          onPaste={handleUrlPaste}
          onValueChange={handleUrlChange}
          aria-label="Request URL"
          placeholder="https://api.example.com/v1/resource or paste cURL..."
          className="h-[38px] w-full min-w-0 rounded-lg bg-transparent px-2.5 font-mono text-[13.5px] text-ink outline-none placeholder:text-subtle"
        />

        {tab.executingId ? (
          <button
            type="button"
            data-tour="send"
            onClick={() => {
              void cancelActiveExecution();
            }}
            className={buttonDanger}
          >
            <Square className="h-3.5 w-3.5" />
            Cancel
          </button>
        ) : (
          <button
            type="button"
            data-tour="send"
            disabled={request.url.trim() === ''}
            title={
              request.url.trim() === '' ? 'Enter a URL to send' : undefined
            }
            onClick={() => {
              void executeActiveRequest();
            }}
            className={buttonPrimary}
          >
            <Play className="h-3.5 w-3.5" />
            <span>Send</span>
            <kbd className="hidden rounded-[5px] bg-white/20 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-white sm:inline">
              Ctrl ↵
            </kbd>
          </button>
        )}
      </div>
    </div>
  );
}

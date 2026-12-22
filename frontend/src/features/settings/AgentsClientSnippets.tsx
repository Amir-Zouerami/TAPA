import { useState } from 'react';
import { Copy, Check } from 'lucide-react';

import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

const SNIPPETS: ReadonlyArray<{ id: string; label: string; json: string }> = [
  {
    id: 'claude',
    label: 'Claude Desktop',
    json: JSON.stringify(
      {
        mcpServers: {
          tapa: { command: 'tapa-cli', args: ['mcp', '--client', 'claude'] },
        },
      },
      null,
      2,
    ),
  },
  {
    id: 'cursor',
    label: 'Cursor',
    json: JSON.stringify(
      {
        mcpServers: {
          tapa: { command: 'tapa-cli', args: ['mcp', '--client', 'cursor'] },
        },
      },
      null,
      2,
    ),
  },
  {
    id: 'vscode',
    label: 'VS Code',
    json: JSON.stringify(
      {
        servers: {
          tapa: {
            type: 'stdio',
            command: 'tapa-cli',
            args: ['mcp', '--client', 'vscode'],
          },
        },
      },
      null,
      2,
    ),
  },
];

/** Copyable stdio MCP client configuration snippets for popular assistants. */
export function AgentsClientSnippets() {
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [snippetTab, setSnippetTab] = useState<string>('claude');
  const [copied, setCopied] = useState(false);

  const activeSnippet =
    SNIPPETS.find((s) => s.id === snippetTab) ?? SNIPPETS[0];

  const handleCopySnippet = async () => {
    if (!activeSnippet) return;

    const ok = await copyTextToClipboard(activeSnippet.json);
    if (ok) {
      setCopied(true);
      showToast('MCP snippet copied', 'success');
      window.setTimeout(() => {
        setCopied(false);
      }, 1500);
    }
  };

  return (
    <div className="py-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="text-[13.5px] font-semibold text-ink">
            Connect an MCP client
          </h2>
          <p className="mt-0.5 text-[12.5px] text-muted">
            Paste this configuration into your client&apos;s MCP settings file.
          </p>
        </div>
        <div
          role="tablist"
          aria-label="MCP client snippets"
          className="flex items-center gap-1"
        >
          {SNIPPETS.map((s) => (
            <button
              key={s.id}
              type="button"
              role="tab"
              aria-selected={snippetTab === s.id}
              onClick={() => {
                setSnippetTab(s.id);
              }}
              className={`rounded-md px-2.5 py-1 text-[12px] font-semibold transition-colors ${
                snippetTab === s.id
                  ? 'bg-sunken text-ink'
                  : 'text-muted hover:bg-sunken hover:text-ink'
              }`}
            >
              {s.label}
            </button>
          ))}
        </div>
      </div>

      <div className="relative mt-3 overflow-hidden rounded-lg border border-line bg-side">
        <button
          type="button"
          onClick={() => {
            void handleCopySnippet();
          }}
          aria-label="Copy MCP snippet"
          className="absolute top-2.5 right-2.5 inline-flex h-7 items-center gap-1 rounded-md border border-line-strong bg-surface px-2 text-[11.5px] font-semibold text-muted hover:text-ink"
        >
          {copied ? (
            <Check className="h-3.5 w-3.5 text-ok-ink" />
          ) : (
            <Copy className="h-3.5 w-3.5" />
          )}
          {copied ? 'Copied' : 'Copy'}
        </button>
        <pre className="overflow-x-auto p-3.5 pr-20 font-mono text-[12px] leading-[1.55] text-ink">
          {activeSnippet?.json}
        </pre>
      </div>
    </div>
  );
}

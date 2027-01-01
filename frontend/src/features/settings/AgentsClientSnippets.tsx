import { useState } from 'react';
import { Copy, Check } from 'lucide-react';

import { TabList } from '@/shared/ui/Tabs';
import { Chip, ActionButton } from '@/shared/ui/Button';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import {
  type SnippetMode,
  type HttpEndpoint,
  buildClientSnippets,
} from './agentSnippets';

interface AgentsClientSnippetsProps {
  /** Set while the loopback HTTP server is switched on and has a token. */
  http: HttpEndpoint | null;
}

/** Copyable MCP client configuration snippets for popular assistants. */
export function AgentsClientSnippets({ http }: AgentsClientSnippetsProps) {
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [chosenMode, setChosenMode] = useState<SnippetMode>('http');
  const [snippetTab, setSnippetTab] = useState<string>('claude-code');
  const [copied, setCopied] = useState(false);

  const mode: SnippetMode =
    chosenMode === 'http' && !http ? 'stdio' : chosenMode;
  const snippets = buildClientSnippets(mode, http);
  const activeSnippet =
    snippets.find((s) => s.id === snippetTab) ?? snippets[0];

  const handleCopySnippet = async () => {
    if (!activeSnippet) return;

    const ok = await copyTextToClipboard(activeSnippet.text);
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
      <div>
        <h2 className="text-[13.5px] font-semibold text-ink">
          Connect an MCP client
        </h2>
        <p className="mt-0.5 text-[12.5px] text-muted">
          {mode === 'http'
            ? 'Talks to the TAPA window while it is open. Paste this into your client.'
            : 'Starts tapa-cli, the command-line companion installed next to TAPA. Use its full path if it is not on your PATH.'}
        </p>
      </div>

      <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
        <TabList variant="chips" aria-label="How the client connects">
          <Chip
            aria-pressed={mode === 'http'}
            disabled={!http}
            onClick={() => {
              setChosenMode('http');
            }}
            pressed={mode === 'http'}
            role="tab"
            title={
              http
                ? undefined
                : 'Turn on the loopback HTTP MCP server above to use this'
            }
          >
            App (HTTP)
          </Chip>
          <Chip
            aria-pressed={mode === 'stdio'}
            onClick={() => {
              setChosenMode('stdio');
            }}
            pressed={mode === 'stdio'}
            role="tab"
          >
            tapa-cli
          </Chip>
        </TabList>
        <TabList variant="chips" aria-label="MCP client snippets">
          {snippets.map((s) => (
            <Chip
              key={s.id}
              aria-pressed={activeSnippet?.id === s.id}
              onClick={() => {
                setSnippetTab(s.id);
              }}
              pressed={activeSnippet?.id === s.id}
              role="tab"
            >
              {s.label}
            </Chip>
          ))}
        </TabList>
      </div>

      <div className="relative mt-3 overflow-hidden rounded-lg border border-line bg-side">
        <ActionButton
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
        </ActionButton>
        <pre className="overflow-x-auto p-3.5 pr-20 font-mono text-[12px] leading-[1.55] whitespace-pre-wrap text-ink">
          {activeSnippet?.text}
        </pre>
      </div>
    </div>
  );
}

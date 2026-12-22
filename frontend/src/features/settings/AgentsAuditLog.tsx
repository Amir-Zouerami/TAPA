import { RefreshCw } from 'lucide-react';

import type { AgentAuditEntry } from '@/shared/types/domain';

/** Formats an ISO timestamp for compact session/audit rows. */
export function formatAuditTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;

  return d.toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
}

function outcomeBadgeClass(outcome: AgentAuditEntry['outcome']): string {
  switch (outcome) {
    case 'ok':
      return 'bg-ok-soft text-ok-ink';
    case 'denied':
      return 'bg-warn-soft text-warn-ink';
    case 'error':
      return 'bg-danger-soft text-danger-ink';
  }
}

interface AgentsAuditLogProps {
  audit: AgentAuditEntry[];
  loading: boolean;
  onRefresh: () => void;
}

/** Recent agent command attempts recorded by the registry with secrets redacted. */
export function AgentsAuditLog({
  audit,
  loading,
  onRefresh,
}: AgentsAuditLogProps) {
  return (
    <div className="py-6">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h2 className="text-[13.5px] font-semibold text-ink">
            Recent agent actions
          </h2>
          <p className="mt-0.5 text-[12.5px] text-muted">
            Every MCP and CLI registry call is recorded here with secrets
            redacted.
          </p>
        </div>
        <button
          type="button"
          onClick={onRefresh}
          className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-line-strong px-2.5 text-[12px] font-semibold text-muted hover:bg-sunken hover:text-ink"
        >
          <RefreshCw
            className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`}
          />
          Refresh
        </button>
      </div>

      {audit.length === 0 ? (
        <p className="mt-4 text-[12.5px] text-muted">
          No agent actions yet. When an MCP client calls a tool, it will appear
          here.
        </p>
      ) : (
        <div className="mt-3 divide-y divide-line">
          {audit.map((entry) => (
            <div
              key={entry.id}
              className="flex flex-wrap items-center justify-between gap-3 py-2.5 text-[12.5px]"
            >
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono text-[11.5px] text-muted">
                    {formatAuditTime(entry.occurredAt)}
                  </span>
                  <span className="font-semibold text-ink">
                    {entry.commandName}
                  </span>
                  <span className="rounded bg-sunken px-1.5 py-0.5 font-mono text-[10.5px] text-muted">
                    {entry.scope}
                  </span>
                  <span className="text-muted">· {entry.clientName}</span>
                </div>
                {entry.summary && entry.summary !== entry.commandName && (
                  <div className="mt-0.5 truncate font-mono text-[11.5px] text-muted">
                    {entry.summary}
                  </div>
                )}
              </div>
              <span
                className={`shrink-0 rounded-full px-2 py-0.5 text-[10.5px] font-bold uppercase ${outcomeBadgeClass(entry.outcome)}`}
              >
                {entry.outcome.replace('_', ' ')}
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

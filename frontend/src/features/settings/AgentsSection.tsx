import { useRef, useState, useEffect, useCallback } from 'react';

import { Input } from '@/shared/ui/Input';
import { Badge } from '@/shared/ui/Badge';
import { Banner } from '@/shared/ui/Banner';
import { Button } from '@/shared/ui/Button';
import { FieldLabel } from '@/shared/ui/Field';
import { isKeychainValue } from '@/shared/lib/secrets';
import { copyTextToClipboard } from '@/shared/lib/clipboard';
import { subscribeChangeEvents } from '@/shared/lib/changeEvents';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import {
  type UserSettings,
  type AgentSession,
  type AgentSettings,
  type AgentAuditEntry,
  type AgentHTTPStatus,
  DEFAULT_AGENT_SETTINGS,
} from '@/shared/types/domain';

import { AgentsSwitchRow } from './AgentsSwitchRow';
import { AgentsClientSnippets } from './AgentsClientSnippets';
import { AgentsAuditLog, formatAuditTime } from './AgentsAuditLog';

interface AgentsSectionProps {
  settings: UserSettings;
  patch: (edits: Partial<UserSettings>) => void;
  onDisableNow: () => void;
}

function generateBearerToken(): string {
  const bytes = new Uint8Array(32);
  crypto.getRandomValues(bytes);

  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
}

/**
 * Settings > Agents (MCP) matching the Campfire Lantern 2.0 flat layout: status row,
 * live kill switch, scope switches, loopback HTTP MCP toggle, live sessions, snippets, and audit log.
 */
export function AgentsSection({
  settings,
  patch,
  onDisableNow,
}: AgentsSectionProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);

  const [audit, setAudit] = useState<AgentAuditEntry[]>([]);
  const [sessions, setSessions] = useState<AgentSession[]>([]);
  const [httpStatus, setHttpStatus] = useState<AgentHTTPStatus | null>(null);
  const [loadingAudit, setLoadingAudit] = useState(false);
  const auditSeqRef = useRef(0);

  const agent: AgentSettings = settings.agent ?? DEFAULT_AGENT_SETTINGS;

  // Once saved, the settings only hold a keychain placeholder, so the real token is fetched for the
  // Copy button and the client snippets.
  const [storedToken, setStoredToken] = useState('');
  const tokenInKeychain = isKeychainValue(agent.httpToken);
  const httpToken = tokenInKeychain ? storedToken : (agent.httpToken ?? '');

  useEffect(() => {
    if (!transport || !tokenInKeychain) return;

    let cancelled = false;
    transport
      .revealAgentHttpToken()
      .then((token) => {
        if (!cancelled) setStoredToken(token);
      })
      .catch(() => {
        if (!cancelled) setStoredToken('');
      });

    return () => {
      cancelled = true;
    };
  }, [transport, tokenInKeychain]);

  const updateAgent = (edits: Partial<AgentSettings>) => {
    patch({ agent: { ...agent, ...edits } });
  };

  const loadAudit = useCallback(async () => {
    if (!transport) return;

    const seq = ++auditSeqRef.current;
    setLoadingAudit(true);

    const [auditRes, sessionsRes, statusRes] = await Promise.allSettled([
      transport.listAgentAudit(50),
      transport.listAgentSessions(),
      transport.getAgentHttpStatus(),
    ]);

    if (seq !== auditSeqRef.current) return;

    if (auditRes.status === 'fulfilled') setAudit(auditRes.value);
    if (sessionsRes.status === 'fulfilled') setSessions(sessionsRes.value);
    if (statusRes.status === 'fulfilled') setHttpStatus(statusRes.value);
    setLoadingAudit(false);
  }, [transport]);

  useEffect(() => {
    if (!transport) return;

    let cancelled = false;
    void Promise.allSettled([
      transport.listAgentAudit(50),
      transport.listAgentSessions(),
      transport.getAgentHttpStatus(),
    ]).then(([auditRes, sessionsRes, statusRes]) => {
      if (cancelled) return;
      if (auditRes.status === 'fulfilled') setAudit(auditRes.value);
      if (sessionsRes.status === 'fulfilled') setSessions(sessionsRes.value);
      if (statusRes.status === 'fulfilled') setHttpStatus(statusRes.value);
    });

    return () => {
      cancelled = true;
    };
  }, [transport]);

  useEffect(() => {
    if (!transport) return;

    return subscribeChangeEvents((ev) => {
      if (ev.topic === 'agents' || ev.topic === 'settings') {
        void loadAudit();
      }
    });
  }, [transport, loadAudit]);

  const statusText = !agent.enabled
    ? '● Disabled'
    : agent.allowExecute
      ? '● Ready (Execute)'
      : agent.allowEdit
        ? '● Ready (Read / Edit)'
        : '● Ready (Read-only)';

  const statusClass = agent.enabled
    ? 'bg-ok-soft text-ok-ink'
    : 'bg-danger-soft text-danger-ink';

  return (
    <section className="flex flex-col">
      <div className="flex items-center justify-between gap-4 pb-3.5">
        <div className="min-w-0">
          <div className="text-[13.5px] font-semibold text-ink">MCP server</div>
          <div className="mt-0.5 text-[12.5px] text-muted">
            Lets external assistants such as Claude, Cursor or VS Code use TAPA,
            through the built-in HTTP server below or through{' '}
            <code className="rounded bg-sunken px-1.5 py-0.5 font-mono text-[11.5px] text-ink">
              tapa-cli mcp
            </code>
            . Policy applies live on every call.
          </div>
        </div>
        <Badge
          variant="statusPill"
          className={`shrink-0 whitespace-nowrap ${statusClass}`}
        >
          {statusText}
        </Badge>
      </div>

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Enable MCP server"
        description="Master kill switch. Turn off to block every MCP and agent call immediately."
        checked={agent.enabled}
        onChange={(enabled) => {
          updateAgent({ enabled });
        }}
      />

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Allow agents to read"
        description="Collections, environments (secrets hidden), history, Guide and Tapa typings."
        checked={agent.allowRead}
        disabled={!agent.enabled}
        onChange={(allowRead) => {
          updateAgent({ allowRead });
        }}
      />

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Allow agents to edit"
        description="Create, update, duplicate and delete requests, variables and environments."
        checked={agent.allowEdit}
        disabled={!agent.enabled}
        onChange={(allowEdit) => {
          updateAgent({ allowEdit });
        }}
      />

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Allow agents to send requests"
        description="Execute saved requests, ad-hoc sends and collection runs."
        checked={agent.allowExecute}
        disabled={!agent.enabled}
        onChange={(allowExecute) => {
          updateAgent({ allowExecute });
        }}
      />

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Never reveal secret values to agents"
        description="Agents can use a secret in a request without ever seeing it."
        checked={!agent.allowSecrets}
        disabled={!agent.enabled}
        onChange={(neverReveal) => {
          updateAgent({ allowSecrets: !neverReveal });
        }}
      />

      <div className="h-px bg-line" />
      <AgentsSwitchRow
        label="Loopback HTTP MCP server"
        description="Optional streamable-HTTP endpoint bound strictly to 127.0.0.1. Requires a bearer token."
        checked={agent.httpEnabled ?? false}
        disabled={!agent.enabled}
        onChange={(httpEnabled) => {
          const nextToken =
            httpEnabled && !agent.httpToken
              ? generateBearerToken()
              : agent.httpToken;
          updateAgent({
            httpEnabled,
            httpPort: agent.httpPort ?? 18741,
            httpToken: nextToken,
          });
        }}
      />

      {(agent.httpEnabled ?? false) && (
        <div className="mb-3 grid grid-cols-1 gap-3 pt-3.5 pb-2 sm:grid-cols-3">
          <FieldLabel variant="stackTight" className="text-[12px]">
            <span className="font-semibold text-muted">Port (127.0.0.1)</span>
            <Input
              mono
              type="number"
              min={1024}
              max={65535}
              value={agent.httpPort ?? 18741}
              onChange={(e) => {
                const port = Number.parseInt(e.target.value, 10);
                updateAgent({
                  httpPort: Number.isFinite(port) ? port : 18741,
                });
              }}
            />
          </FieldLabel>
          <FieldLabel
            variant="stackTight"
            className="text-[12px] sm:col-span-2"
          >
            <span className="font-semibold text-muted">Bearer token</span>
            <div className="flex gap-2">
              <Input
                mono
                type="text"
                value={agent.httpToken ?? ''}
                placeholder="Click Generate or enter a token"
                onChange={(e) => {
                  updateAgent({ httpToken: e.target.value });
                }}
                className="min-w-0 flex-1"
              />
              <Button
                disabled={!httpToken}
                onClick={() => {
                  const tok = httpToken;
                  if (!tok) return;
                  void copyTextToClipboard(tok).then((ok) => {
                    if (ok) showToast('Bearer token copied', 'success');
                  });
                }}
              >
                Copy
              </Button>
              <Button
                onClick={() => {
                  updateAgent({ httpToken: generateBearerToken() });
                }}
              >
                Generate
              </Button>
            </div>
          </FieldLabel>
        </div>
      )}

      {(agent.httpEnabled ?? false) && httpStatus?.error ? (
        <Banner tone="danger" density="compact" role="alert" className="mb-3">
          {httpStatus.error}
        </Banner>
      ) : null}
      {(agent.httpEnabled ?? false) && httpStatus?.running ? (
        <p className="mb-3 text-[12.5px] text-muted">
          Listening on <span className="font-mono">{httpStatus.address}</span>{' '}
          while TAPA is open.
        </p>
      ) : null}

      <div className="flex flex-wrap items-center gap-3 pt-3.5 pb-6">
        <Button
          disabled={!agent.enabled}
          onClick={onDisableNow}
          variant="danger"
        >
          Disconnect all agents
        </Button>
        <span className="text-[12.5px] text-muted">
          {sessions.length > 0
            ? `${String(sessions.length)} connected client${sessions.length === 1 ? '' : 's'}.`
            : 'No agent connected right now.'}
        </span>
      </div>

      {sessions.length > 0 && (
        <div className="mb-6 divide-y divide-line">
          {sessions.map((s) => (
            <div
              key={s.id}
              className="flex flex-wrap items-center justify-between gap-2 py-2 text-[12.5px]"
            >
              <div className="flex items-center gap-2">
                <span className="h-2 w-2 rounded-full bg-ok-ink" />
                <span className="font-semibold text-ink">{s.clientName}</span>
                <span className="rounded bg-sunken px-1.5 py-0.5 font-mono text-[10.5px] text-muted">
                  {s.transport}
                </span>
              </div>
              <div className="flex items-center gap-3 font-mono text-[11.5px] text-muted">
                <span>since {formatAuditTime(s.connectedAt)}</span>
                <span>last {formatAuditTime(s.lastCallAt)}</span>
                <span>{s.calls} calls</span>
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="h-px bg-line" />
      <AgentsClientSnippets
        http={
          agent.enabled && agent.httpEnabled && httpToken
            ? { port: agent.httpPort ?? 18741, token: httpToken }
            : null
        }
      />
      <div className="h-px bg-line" />
      <AgentsAuditLog
        audit={audit}
        loading={loadingAudit}
        onRefresh={() => {
          void loadAudit();
        }}
      />
    </section>
  );
}

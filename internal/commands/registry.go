package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
	"github.com/Amir-Zouerami/TAPA/internal/services"
)

// Registry is the single source of truth for agent-facing commands, policy checks, audit rows,
// and secret scrubbing. Both the MCP server and the CLI execute through it.
type Registry struct {
	svc     *services.Suite
	audit   ports.AgentAuditStore
	content ContentProvider
	ordered []Command
	byName  map[string]Command
}

// Option configures optional dependencies on a Registry.
type Option func(*Registry)

// WithAuditStore attaches persistence for agent audit entries.
func WithAuditStore(store ports.AgentAuditStore) Option {
	return func(r *Registry) { r.audit = store }
}

// WithContentProvider supplies Guide and TypeScript typings content for read-only commands.
func WithContentProvider(provider ContentProvider) Option {
	return func(r *Registry) { r.content = provider }
}

// NewRegistry constructs the command registry wired to svc.
func NewRegistry(svc *services.Suite, opts ...Option) *Registry {
	r := &Registry{
		svc:     svc,
		content: embeddedContent{},
		byName:  make(map[string]Command),
	}

	for _, opt := range opts {
		opt(r)
	}

	cmds := buildCommands()
	r.ordered = make([]Command, len(cmds))
	copy(r.ordered, cmds)
	for i := range r.ordered {
		applyExplicitHints(&r.ordered[i])
		r.byName[r.ordered[i].Name] = r.ordered[i]
	}

	return r
}

// Commands returns all registered commands in deterministic order.
func (r *Registry) Commands() []Command {
	out := make([]Command, len(r.ordered))
	copy(out, r.ordered)

	return out
}

// Lookup returns a command by exact name.
func (r *Registry) Lookup(name string) (Command, bool) {
	cmd, ok := r.byName[name]

	return cmd, ok
}

// Guide returns the offline Guide text exposed by guide_get and MCP resources.
func (r *Registry) Guide() string { return r.content.Guide() }

// Typings returns the Tapa TypeScript declarations exposed by typings_get and MCP resources.
func (r *Registry) Typings() string { return r.content.Typings() }

// ExitCode maps an error from Execute to a stable CLI exit code.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}

	var usageErr *UsageError
	if errors.As(err, &usageErr) {
		return ExitUsage
	}

	var policyErr *PolicyError
	if errors.As(err, &policyErr) {
		return ExitPolicy
	}

	return ExitError
}

// Execute runs policy checks against the live settings stored in the database, enforces rate
// limits, dispatches the handler, and writes an audit row regardless of outcome.
func (r *Registry) Execute(ctx context.Context, call CallContext, name string, rawArgs json.RawMessage) (any, error) {
	cmd, ok := r.byName[name]
	if !ok {
		return nil, usageErrorf("unknown command %q; call list_commands or tools/list to see valid names", name)
	}

	client := strings.TrimSpace(call.ClientName)
	if client == "" {
		client = "mcp-client"
	}

	summary := buildSummary(name, rawArgs)

	settings, err := r.svc.GetSettings(ctx)
	if err != nil {
		r.recordAudit(ctx, client, cmd, summary, domain.AgentOutcomeError)
		return nil, fmt.Errorf("load agent policy: %w", err)
	}

	policy := settings.Agent
	if !policy.Enabled {
		r.recordAudit(ctx, client, cmd, summary, domain.AgentOutcomeDenied)
		return nil, policyErrorf("agent access is disabled (kill switch is off); turn on MCP server in Settings > Agents (MCP)")
	}

	if !policy.AllowsScope(cmd.Scope) {
		r.recordAudit(ctx, client, cmd, summary, domain.AgentOutcomeDenied)
		return nil, policyErrorf("command %q requires the %q scope, which is disabled; enable it in Settings > Agents (MCP)", cmd.Name, cmd.Scope)
	}

	if len(strings.TrimSpace(string(rawArgs))) == 0 {
		rawArgs = json.RawMessage("{}")
	}

	execCtx := ctx
	if wsID := extractWorkspaceID(rawArgs); wsID != "" {
		execCtx = services.WithWorkspaceID(ctx, wsID)
	}

	result, execErr := cmd.Handler(execCtx, r, call, rawArgs)
	if execErr != nil {
		outcome := domain.AgentOutcomeError
		var policyErr *PolicyError
		if errors.As(execErr, &policyErr) {
			outcome = domain.AgentOutcomeDenied
		}

		r.recordAudit(ctx, client, cmd, summary, outcome)

		return nil, execErr
	}

	if returnsLiveData(cmd) {
		result = r.redactKnownSecrets(execCtx, result)
	}

	r.recordAudit(ctx, client, cmd, summary, domain.AgentOutcomeOK)

	return result, nil
}

func (r *Registry) recordAudit(ctx context.Context, client string, cmd Command, summary string, outcome domain.AgentOutcome) {
	if r.audit == nil {
		return
	}

	_ = r.audit.RecordAgentAudit(ctx, domain.AgentAuditEntry{
		OccurredAt:  time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"),
		ClientName:  client,
		CommandName: cmd.Name,
		Scope:       cmd.Scope,
		Summary:     redact.ScrubText(summary),
		Outcome:     outcome,
	}, domain.DefaultMaxAgentAuditRows)
}

// safeSummaryKeys lists argument fields allowed into the audit table. Values like "value",
// "body", "content", "data", scripts, and variable arrays are omitted so secrets passed as a
// generic "value" field never land in agent_audit.
var safeSummaryKeys = []string{
	"workspaceId",
	"id",
	"collectionId",
	"folderId",
	"requestId",
	"environmentId",
	"name",
	"key",
	"method",
	"format",
	"limit",
	"includeSecrets",
}

func extractWorkspaceID(rawArgs json.RawMessage) string {
	var parsed struct {
		WorkspaceID string `json:"workspaceId"`
	}
	if err := json.Unmarshal(rawArgs, &parsed); err != nil {
		return ""
	}

	return strings.TrimSpace(parsed.WorkspaceID)
}

func buildSummary(name string, rawArgs json.RawMessage) string {
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed == "" || trimmed == "{}" {
		return name
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return name
	}

	parts := make([]string, 0, len(safeSummaryKeys)+1)
	for _, key := range safeSummaryKeys {
		val, ok := parsed[key]
		if !ok || val == nil {
			continue
		}

		label := key
		if key == "key" {
			label = "varName"
		}

		parts = append(parts, fmt.Sprintf("%s=%v", label, val))
	}

	if rawURL, ok := parsed["url"].(string); ok && strings.TrimSpace(rawURL) != "" {
		parts = append(parts, "url="+redact.ScrubURL(rawURL))
	}

	if len(parts) == 0 {
		return name
	}

	summary := name + " " + strings.Join(parts, " ")
	if len(summary) > 180 {
		summary = summary[:180] + "..."
	}

	return summary
}

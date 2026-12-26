package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type historyListInput struct {
	workspaceArg
	Limit int `json:"limit,omitempty" jsonschema:"Maximum entries to return (default 50)"`
}

type clearedOutput struct {
	Cleared bool `json:"cleared"`
}

func historyCommands() []Command {
	return []Command{
		Define("history_list",
			"List recent request history entries.",
			`{"limit":20}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in historyListInput) ([]domain.HistoryEntry, error) {
				entries, err := r.svc.ListHistory(ctx)
				if err != nil {
					return nil, err
				}

				limit := in.Limit
				if limit <= 0 {
					limit = 50
				}
				if len(entries) > limit {
					entries = entries[:limit]
				}

				for i := range entries {
					entries[i].URL = redact.ScrubURL(entries[i].URL)
					entries[i].ResolvedURL = redact.ScrubURL(entries[i].ResolvedURL)
				}

				return entries, nil
			},
		),
		Define("history_get",
			"Get one history entry with scrubbed URL and request snapshot.",
			`{"id":"hist-123"}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.HistoryEntry, error) {
				if strings.TrimSpace(in.ID) == "" {
					return domain.HistoryEntry{}, usageErrorf("id is required; call history_list first")
				}

				entry, err := r.svc.GetHistoryEntry(ctx, in.ID)
				if err != nil {
					return domain.HistoryEntry{}, err
				}

				entry.URL = redact.ScrubURL(entry.URL)
				entry.ResolvedURL = redact.ScrubURL(entry.ResolvedURL)
				entry.RequestSnapshot = redact.ScrubText(entry.RequestSnapshot)

				if entry.Response != nil {
					scrubbed := redact.ScrubExecutionResult(*entry.Response)
					entry.Response = &scrubbed
				}

				return entry, nil
			},
		),
		Define("history_toggle_pin",
			"Pin or unpin a history entry so retention does not evict it.",
			`{"id":"hist-123"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.HistoryEntry, error) {
				if strings.TrimSpace(in.ID) == "" {
					return domain.HistoryEntry{}, usageErrorf("id is required")
				}

				return r.svc.ToggleHistoryPin(ctx, in.ID)
			},
		),
		Define("history_clear",
			"Delete all unpinned history entries.",
			`{}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, _ workspaceArg) (clearedOutput, error) {
				if err := r.svc.ClearHistory(ctx); err != nil {
					return clearedOutput{}, err
				}

				return clearedOutput{Cleared: true}, nil
			},
		),
	}
}

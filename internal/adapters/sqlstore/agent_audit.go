package sqlstore

import (
	"context"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

var _ ports.AgentAuditStore = (*Store)(nil)

// maxAuditSummaryChars caps stored summaries so one large argument cannot bloat the audit table.
const maxAuditSummaryChars = 500

// RecordAgentAudit inserts one audit row and evicts oldest rows beyond maxEntries.
func (s *Store) RecordAgentAudit(ctx context.Context, entry domain.AgentAuditEntry, maxEntries int) error {
	if s.settingsMirror != nil {
		return s.settingsMirror.RecordAgentAudit(ctx, entry, maxEntries)
	}

	if maxEntries <= 0 {
		maxEntries = domain.DefaultMaxAgentAuditRows
	}

	if strings.TrimSpace(entry.ID) == "" {
		entry.ID = domain.NewID("aud-")
	}

	if strings.TrimSpace(entry.OccurredAt) == "" {
		entry.OccurredAt = formatTime(time.Now())
	}

	if len(entry.Summary) > maxAuditSummaryChars {
		entry.Summary = entry.Summary[:maxAuditSummaryChars]
	}

	insertQuery := s.rebind(`
		INSERT INTO agent_audit (id, occurred_at, client_name, command_name, scope, summary, outcome)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)

	if _, err := s.db.ExecContext(ctx, insertQuery,
		entry.ID,
		entry.OccurredAt,
		entry.ClientName,
		entry.CommandName,
		string(entry.Scope),
		entry.Summary,
		string(entry.Outcome),
	); err != nil {
		return err
	}

	pruneQuery := s.rebind(`
		DELETE FROM agent_audit
		WHERE id NOT IN (
			SELECT id FROM agent_audit ORDER BY occurred_at DESC LIMIT ?
		)
	`)
	_, err := s.db.ExecContext(ctx, pruneQuery, maxEntries)

	return err
}

// ListAgentAudit returns the newest limit audit rows ordered most recent first.
func (s *Store) ListAgentAudit(ctx context.Context, limit int) ([]domain.AgentAuditEntry, error) {
	if s.settingsMirror != nil {
		return s.settingsMirror.ListAgentAudit(ctx, limit)
	}

	if limit <= 0 {
		limit = 100
	}

	type row struct {
		ID          string `db:"id"`
		OccurredAt  string `db:"occurred_at"`
		ClientName  string `db:"client_name"`
		CommandName string `db:"command_name"`
		Scope       string `db:"scope"`
		Summary     string `db:"summary"`
		Outcome     string `db:"outcome"`
	}

	query := s.rebind(`
		SELECT id, occurred_at, client_name, command_name, scope, summary, outcome
		FROM agent_audit
		ORDER BY occurred_at DESC
		LIMIT ?
	`)

	var rows []row
	if err := s.db.SelectContext(ctx, &rows, query, limit); err != nil {
		return nil, err
	}

	out := make([]domain.AgentAuditEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.AgentAuditEntry{
			ID:          r.ID,
			OccurredAt:  r.OccurredAt,
			ClientName:  r.ClientName,
			CommandName: r.CommandName,
			Scope:       domain.AgentScope(r.Scope),
			Summary:     r.Summary,
			Outcome:     domain.AgentOutcome(r.Outcome),
		})
	}

	return out, nil
}

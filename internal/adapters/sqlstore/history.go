package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// MaxPinnedHistory bounds how many history entries can be pinned, since pinned rows are
// exempt from eviction.
const MaxPinnedHistory = 200

// ErrPinLimit is returned when pinning would exceed MaxPinnedHistory.
var ErrPinLimit = fmt.Errorf("at most %d history entries can be pinned", MaxPinnedHistory)

// historyColumns are the light columns every list reads; the request snapshot and the response
// live in history_details so a list never drags them along.
const historyColumns = `id, request_id, method, url, resolved_url, status_code, status_text, duration_ms, size_bytes, pinned, executed_at`

type historyRow struct {
	ID          string  `db:"id"`
	RequestID   string  `db:"request_id"`
	Method      string  `db:"method"`
	URL         string  `db:"url"`
	ResolvedURL string  `db:"resolved_url"`
	StatusCode  int     `db:"status_code"`
	StatusText  string  `db:"status_text"`
	DurationMs  float64 `db:"duration_ms"`
	SizeBytes   int64   `db:"size_bytes"`
	Pinned      int     `db:"pinned"`
	ExecutedAt  string  `db:"executed_at"`
}

func (r historyRow) entry() domain.HistoryEntry {
	return domain.HistoryEntry{
		ID:                 r.ID,
		RequestID:          r.RequestID,
		Method:             domain.HTTPMethod(r.Method),
		URL:                r.URL,
		ResolvedURL:        r.ResolvedURL,
		StatusCode:         r.StatusCode,
		ResponseStatusText: r.StatusText,
		DurationMs:         r.DurationMs,
		SizeBytes:          r.SizeBytes,
		Pinned:             r.Pinned != 0,
		ExecutedAt:         parseStoredTime(r.ExecutedAt),
	}
}

// RecordHistory stores entry (with its request snapshot and response) and evicts the oldest
// unpinned entries beyond maxEntries.
func (s *Store) RecordHistory(ctx context.Context, entry domain.HistoryEntry, maxEntries int) error {
	if maxEntries <= 0 {
		maxEntries = domain.DefaultMaxHistory
	}

	if entry.ExecutedAt.IsZero() {
		entry.ExecutedAt = time.Now().UTC()
	}

	response := ""

	if entry.Response != nil {
		raw, err := json.Marshal(entry.Response)
		if err != nil {
			return err
		}

		response = string(raw)
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.rebind(`
		INSERT INTO request_history (`+historyColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		entry.ID, entry.RequestID, string(entry.Method), entry.URL, entry.ResolvedURL, entry.StatusCode,
		entry.ResponseStatusText, entry.DurationMs, entry.SizeBytes, boolToInt(entry.Pinned), formatTime(entry.ExecutedAt),
	); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, s.rebind(
		`INSERT INTO history_details (history_id, request_json, response_json) VALUES (?, ?, ?)`),
		entry.ID, entry.RequestSnapshot, response,
	); err != nil {
		return err
	}

	// Find the timestamp of the newest entry that is already over budget once, then delete
	// everything older than it (details follow through the cascade); this uses the
	// (pinned, executed_at) index instead of a per-row NOT IN scan.
	var cutoff string

	err = tx.GetContext(ctx, &cutoff, s.rebind(
		`SELECT executed_at FROM request_history WHERE pinned = 0 ORDER BY executed_at DESC LIMIT 1 OFFSET ?`), maxEntries)
	if errors.Is(err, sql.ErrNoRows) {
		return tx.Commit()
	}

	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, s.rebind(`DELETE FROM request_history WHERE pinned = 0 AND executed_at <= ?`), cutoff); err != nil {
		return err
	}

	return tx.Commit()
}

// ListHistory returns pinned entries first (newest first, bounded by MaxPinnedHistory) followed
// by up to limit unpinned entries, so pins can never crowd out recent history. Entries carry
// neither request snapshot nor response.
func (s *Store) ListHistory(ctx context.Context, limit int) ([]domain.HistoryEntry, error) {
	if limit <= 0 {
		limit = domain.DefaultMaxHistory
	}

	out := make([]domain.HistoryEntry, 0, limit)

	for _, q := range []struct {
		pinned int
		limit  int
	}{{1, MaxPinnedHistory}, {0, limit}} {
		var rows []historyRow
		if err := s.db.SelectContext(ctx, &rows, s.rebind(
			`SELECT `+historyColumns+` FROM request_history WHERE pinned = ? ORDER BY executed_at DESC LIMIT ?`), q.pinned, q.limit); err != nil {
			return nil, err
		}

		for _, r := range rows {
			out = append(out, r.entry())
		}
	}

	return out, nil
}

// GetHistory returns one entry with its request snapshot and response.
func (s *Store) GetHistory(ctx context.Context, id string) (domain.HistoryEntry, error) {
	var row historyRow
	if err := s.db.GetContext(ctx, &row, s.rebind(`SELECT `+historyColumns+` FROM request_history WHERE id = ?`), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.HistoryEntry{}, fmt.Errorf("history entry %q not found", id)
		}

		return domain.HistoryEntry{}, err
	}

	entry := row.entry()

	var detail struct {
		Request  string `db:"request_json"`
		Response string `db:"response_json"`
	}

	if err := s.db.GetContext(ctx, &detail, s.rebind(
		`SELECT request_json, response_json FROM history_details WHERE history_id = ?`), id); err != nil {
		return domain.HistoryEntry{}, err
	}

	entry.RequestSnapshot = detail.Request

	if detail.Response != "" {
		var res domain.ExecutionResult
		if err := json.Unmarshal([]byte(detail.Response), &res); err == nil {
			entry.Response = &res
		}
	}

	return entry, nil
}

// ToggleHistoryPin flips the pinned flag of one entry.
func (s *Store) ToggleHistoryPin(ctx context.Context, id string) (domain.HistoryEntry, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return domain.HistoryEntry{}, err
	}

	defer func() { _ = tx.Rollback() }()

	var row historyRow
	if err := tx.GetContext(ctx, &row, s.rebind(`SELECT `+historyColumns+` FROM request_history WHERE id = ?`+s.forUpdate()), id); err != nil {
		return domain.HistoryEntry{}, err
	}

	entry := row.entry()
	entry.Pinned = !entry.Pinned

	if entry.Pinned {
		var pins int
		if err := tx.GetContext(ctx, &pins, `SELECT COUNT(*) FROM request_history WHERE pinned = 1`); err != nil {
			return domain.HistoryEntry{}, err
		}

		if pins >= MaxPinnedHistory {
			return domain.HistoryEntry{}, ErrPinLimit
		}
	}

	if _, err := tx.ExecContext(ctx, s.rebind(`UPDATE request_history SET pinned = ? WHERE id = ?`), boolToInt(entry.Pinned), id); err != nil {
		return domain.HistoryEntry{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.HistoryEntry{}, err
	}

	return entry, nil
}

func (s *Store) ClearHistory(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM request_history WHERE pinned = 0`)

	return err
}

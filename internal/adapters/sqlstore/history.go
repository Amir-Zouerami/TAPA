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

// RecordHistory stores entry and evicts the oldest unpinned entries beyond maxEntries.
func (s *Store) RecordHistory(ctx context.Context, entry domain.HistoryEntry, maxEntries int) error {
	if maxEntries <= 0 {
		maxEntries = domain.DefaultMaxHistory
	}

	if entry.ExecutedAt.IsZero() {
		entry.ExecutedAt = time.Now().UTC()
	}

	payload, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	insertQ := s.rebind(`
		INSERT INTO request_history (id, request_id, method, url, status_code, duration_ms, size_bytes, pinned, payload_json, executed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)

	if _, err := tx.ExecContext(ctx, insertQ,
		entry.ID, entry.RequestID, string(entry.Method), entry.URL, entry.StatusCode,
		entry.DurationMs, entry.SizeBytes, boolToInt(entry.Pinned), string(payload), formatTime(entry.ExecutedAt),
	); err != nil {
		return err
	}

	// Find the timestamp of the newest entry that is already over budget once, then delete
	// everything older than it; this uses the (pinned, executed_at) index instead of a
	// per-row NOT IN scan.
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
// by up to limit unpinned entries, so pins can never crowd out recent history.
func (s *Store) ListHistory(ctx context.Context, limit int) ([]domain.HistoryEntry, error) {
	if limit <= 0 {
		limit = domain.DefaultMaxHistory
	}

	pinned, err := listPayloads[domain.HistoryEntry](ctx, s.db, "request_history", s.rebind(
		`SELECT id, payload_json FROM request_history WHERE pinned = 1 ORDER BY executed_at DESC LIMIT ?`), MaxPinnedHistory)
	if err != nil {
		return nil, err
	}

	recent, err := listPayloads[domain.HistoryEntry](ctx, s.db, "request_history", s.rebind(
		`SELECT id, payload_json FROM request_history WHERE pinned = 0 ORDER BY executed_at DESC LIMIT ?`), limit)
	if err != nil {
		return nil, err
	}

	return append(pinned, recent...), nil
}

// ToggleHistoryPin flips the pinned flag of one entry, keeping column and payload in step.
func (s *Store) ToggleHistoryPin(ctx context.Context, id string) (domain.HistoryEntry, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return domain.HistoryEntry{}, err
	}

	defer func() { _ = tx.Rollback() }()

	var payload string
	if err := tx.GetContext(ctx, &payload, s.rebind(`SELECT payload_json FROM request_history WHERE id = ?`+s.forUpdate()), id); err != nil {
		return domain.HistoryEntry{}, err
	}

	var entry domain.HistoryEntry
	if err := json.Unmarshal([]byte(payload), &entry); err != nil {
		return domain.HistoryEntry{}, fmt.Errorf("history entry %q has an unreadable payload: %w", id, err)
	}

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

	updated, err := json.Marshal(entry)
	if err != nil {
		return domain.HistoryEntry{}, err
	}

	res, err := tx.ExecContext(ctx, s.rebind(`UPDATE request_history SET pinned = ?, payload_json = ? WHERE id = ?`), boolToInt(entry.Pinned), string(updated), id)
	if err != nil {
		return domain.HistoryEntry{}, err
	}

	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return domain.HistoryEntry{}, sql.ErrNoRows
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

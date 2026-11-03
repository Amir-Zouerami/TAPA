package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"

	"github.com/jmoiron/sqlx"
)

type payloadRow struct {
	ID          string `db:"id"`
	PayloadJSON string `db:"payload_json"`
}

// listPayloads runs query (which must select id and payload_json) and decodes every payload
// into T. Rows with an unreadable payload are skipped but always logged with their table and
// id, so a corrupt row is visible instead of silently vanishing.
func listPayloads[T any](ctx context.Context, db *sqlx.DB, table, query string, args ...any) ([]T, error) {
	var rows []payloadRow
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	out := make([]T, 0, len(rows))

	for _, r := range rows {
		var v T
		if err := json.Unmarshal([]byte(r.PayloadJSON), &v); err != nil {
			log.Printf("sqlstore: skipping %s row %q with unreadable payload: %v", table, r.ID, err)

			continue
		}

		out = append(out, v)
	}

	return out, nil
}

// getPayload loads one payload row by its query. It returns (nil, nil) when no row matches, and
// also when the stored payload is unreadable: such a row is treated as absent so the user can
// overwrite it by saving instead of being locked out by corrupt data (the problem is logged).
func getPayload[T any](ctx context.Context, db *sqlx.DB, table, query string, id string) (*T, error) {
	var row payloadRow

	if err := db.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	var v T
	if err := json.Unmarshal([]byte(row.PayloadJSON), &v); err != nil {
		log.Printf("sqlstore: %s row %q has an unreadable payload, treating it as absent: %v", table, row.ID, err)

		return nil, nil
	}

	return &v, nil
}

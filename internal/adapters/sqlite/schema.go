package sqlite

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// baselineSchema is the first table layout; later migrations reshape it.
const baselineSchema = `
CREATE TABLE IF NOT EXISTS collections (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	position INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS folders (
	id TEXT PRIMARY KEY,
	collection_id TEXT NOT NULL,
	parent_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	FOREIGN KEY (collection_id) REFERENCES collections(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS requests (
	id TEXT PRIMARY KEY,
	collection_id TEXT NOT NULL,
	folder_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	method TEXT NOT NULL,
	url TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	FOREIGN KEY (collection_id) REFERENCES collections(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS request_examples (
	id TEXT PRIMARY KEY,
	request_id TEXT NOT NULL,
	name TEXT NOT NULL,
	payload_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	FOREIGN KEY (request_id) REFERENCES requests(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS environments (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS schematica_instances (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS request_history (
	id TEXT PRIMARY KEY,
	request_id TEXT NOT NULL DEFAULT '',
	method TEXT NOT NULL,
	url TEXT NOT NULL,
	status_code INTEGER NOT NULL,
	duration_ms REAL NOT NULL,
	size_bytes INTEGER NOT NULL,
	pinned INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	executed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_settings (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	settings_json TEXT NOT NULL
);
`

// indexesSQL mirrors postgres/migrations/00002_indexes.sql; a test keeps the two in step.
const indexesSQL = `
CREATE INDEX IF NOT EXISTS idx_history_pinned_executed ON request_history (pinned, executed_at);
CREATE INDEX IF NOT EXISTS idx_requests_collection ON requests (collection_id);
CREATE INDEX IF NOT EXISTS idx_requests_folder ON requests (folder_id);
CREATE INDEX IF NOT EXISTS idx_folders_collection ON folders (collection_id);
CREATE INDEX IF NOT EXISTS idx_examples_request ON request_examples (request_id);
`

// migration is one schema step. Steps run in order, each inside its own transaction together
// with the PRAGMA user_version bump, so a failure leaves the previous version intact.
type migration struct {
	version int
	apply   func(ctx context.Context, tx *sqlx.Tx) error
}

const agentAuditSQL = `
CREATE TABLE IF NOT EXISTS agent_audit (
	id TEXT PRIMARY KEY,
	occurred_at TEXT NOT NULL,
	client_name TEXT NOT NULL DEFAULT '',
	command_name TEXT NOT NULL,
	scope TEXT NOT NULL,
	summary TEXT NOT NULL DEFAULT '',
	outcome TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_agent_audit_occurred ON agent_audit (occurred_at);
`

const loadTestReportsSQL = `
CREATE TABLE IF NOT EXISTS load_test_reports (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	request_id TEXT NOT NULL DEFAULT '',
	request_name TEXT NOT NULL DEFAULT '',
	method TEXT NOT NULL DEFAULT '',
	url TEXT NOT NULL DEFAULT '',
	config_json TEXT NOT NULL DEFAULT '{}',
	report_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_load_test_reports_created ON load_test_reports (created_at);
`

var migrations = []migration{
	{version: 1, apply: migrateBaseline},
	{version: 2, apply: migrateIndexes},
	{version: 3, apply: migrateAgentAudit},
	{version: 4, apply: migrateLoadTestReports},
	{version: 5, apply: migrateHistoryDetails},
}

// historyDetailsSQL splits the request history into a light, column-only table that lists read
// and a details table holding the heavy request snapshot and response, which are only loaded for
// one entry at a time. It mirrors postgres/migrations/00005_history_details.sql.
const historyDetailsSQL = `
DROP INDEX IF EXISTS idx_history_pinned_executed;
ALTER TABLE request_history RENAME TO request_history_old;

CREATE TABLE request_history (
	id TEXT PRIMARY KEY,
	request_id TEXT NOT NULL DEFAULT '',
	method TEXT NOT NULL,
	url TEXT NOT NULL,
	resolved_url TEXT NOT NULL DEFAULT '',
	status_code INTEGER NOT NULL,
	status_text TEXT NOT NULL DEFAULT '',
	duration_ms REAL NOT NULL,
	size_bytes INTEGER NOT NULL,
	pinned INTEGER NOT NULL DEFAULT 0,
	executed_at TEXT NOT NULL
);

CREATE TABLE history_details (
	history_id TEXT PRIMARY KEY,
	request_json TEXT NOT NULL DEFAULT '',
	response_json TEXT NOT NULL DEFAULT '',
	FOREIGN KEY (history_id) REFERENCES request_history(id) ON DELETE CASCADE
);

INSERT INTO request_history (id, request_id, method, url, resolved_url, status_code, status_text, duration_ms, size_bytes, pinned, executed_at)
SELECT id, request_id, method, url,
	CASE WHEN json_valid(payload_json) THEN COALESCE(json_extract(payload_json, '$.resolvedUrl'), '') ELSE '' END,
	status_code,
	CASE WHEN json_valid(payload_json) THEN COALESCE(json_extract(payload_json, '$.responseStatusText'), '') ELSE '' END,
	duration_ms, size_bytes, pinned, executed_at
FROM request_history_old;

INSERT INTO history_details (history_id, request_json)
SELECT id, CASE WHEN json_valid(payload_json) THEN COALESCE(json_extract(payload_json, '$.requestSnapshot'), '') ELSE '' END
FROM request_history_old;

DROP TABLE request_history_old;
CREATE INDEX idx_history_pinned_executed ON request_history (pinned, executed_at);
`

func migrateHistoryDetails(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, historyDetailsSQL)

	return err
}

func migrateBaseline(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, baselineSchema)

	return err
}

func migrateIndexes(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, indexesSQL)

	return err
}

func migrateAgentAudit(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, agentAuditSQL)

	return err
}

func migrateLoadTestReports(ctx context.Context, tx *sqlx.Tx) error {
	_, err := tx.ExecContext(ctx, loadTestReportsSQL)

	return err
}

// migrate brings the database to the latest schema version.
func migrate(ctx context.Context, db *sqlx.DB) error {
	var current int
	if err := db.GetContext(ctx, &current, `PRAGMA user_version`); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}

	if latest := migrations[len(migrations)-1].version; current > latest {
		return fmt.Errorf("this database uses schema v%d but this TAPA only understands up to v%d: it was last opened by a newer TAPA, so update TAPA instead of running an older build", current, latest)
	}

	for _, m := range migrations {
		if m.version <= current {
			continue
		}

		if err := applyMigration(ctx, db, m); err != nil {
			return fmt.Errorf("migrate sqlite to v%d: %w", m.version, err)
		}
	}

	return nil
}

func applyMigration(ctx context.Context, db *sqlx.DB, m migration) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	// Re-check under the write lock: another process may have applied this step meanwhile.
	var current int
	if err := tx.GetContext(ctx, &current, `PRAGMA user_version`); err != nil {
		return err
	}

	if current >= m.version {
		return nil
	}

	if err := m.apply(ctx, tx); err != nil {
		return err
	}

	// PRAGMA does not accept bound parameters.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
		return err
	}

	return tx.Commit()
}

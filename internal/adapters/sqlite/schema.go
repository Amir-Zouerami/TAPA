package sqlite

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// baselineSchema is the original table layout. Statements are idempotent so it can run against
// both empty databases and databases created by older releases.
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

// legacyColumns are columns added after the first release. Databases created by those early
// versions lack them, so the baseline migration adds each one only when it is missing.
var legacyColumns = []struct{ table, column, definition string }{
	{"collections", "payload_json", "TEXT NOT NULL DEFAULT ''"},
	{"requests", "position", "INTEGER NOT NULL DEFAULT 0"},
	{"requests", "payload_json", "TEXT NOT NULL DEFAULT ''"},
	{"environments", "payload_json", "TEXT NOT NULL DEFAULT ''"},
	{"request_history", "pinned", "INTEGER NOT NULL DEFAULT 0"},
	{"request_history", "payload_json", "TEXT NOT NULL DEFAULT ''"},
}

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
}

func migrateBaseline(ctx context.Context, tx *sqlx.Tx) error {
	if _, err := tx.ExecContext(ctx, baselineSchema); err != nil {
		return err
	}

	for _, col := range legacyColumns {
		has, err := hasColumn(ctx, tx, col.table, col.column)
		if err != nil {
			return err
		}

		if has {
			continue
		}

		stmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", col.table, col.column, col.definition)
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("add %s.%s: %w", col.table, col.column, err)
		}
	}

	return nil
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

func hasColumn(ctx context.Context, tx *sqlx.Tx, table, column string) (bool, error) {
	var n int

	err := tx.GetContext(ctx, &n, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column)

	return n > 0, err
}

// migrate brings the database to the latest schema version.
func migrate(ctx context.Context, db *sqlx.DB) error {
	var current int
	if err := db.GetContext(ctx, &current, `PRAGMA user_version`); err != nil {
		return fmt.Errorf("read schema version: %w", err)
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

-- +goose Up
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

-- +goose Down
DROP INDEX IF EXISTS idx_agent_audit_occurred;
DROP TABLE IF EXISTS agent_audit;

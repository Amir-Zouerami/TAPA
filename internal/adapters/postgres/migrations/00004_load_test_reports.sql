-- +goose Up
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

-- +goose Down
DROP INDEX IF EXISTS idx_load_test_reports_created;
DROP TABLE IF EXISTS load_test_reports;

-- +goose Up
DROP INDEX IF EXISTS idx_history_pinned_executed;
ALTER TABLE request_history RENAME TO request_history_old;

CREATE TABLE IF NOT EXISTS request_history (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL DEFAULT '',
    method TEXT NOT NULL,
    url TEXT NOT NULL,
    resolved_url TEXT NOT NULL DEFAULT '',
    status_code INTEGER NOT NULL,
    status_text TEXT NOT NULL DEFAULT '',
    duration_ms DOUBLE PRECISION NOT NULL,
    size_bytes BIGINT NOT NULL,
    pinned INTEGER NOT NULL DEFAULT 0,
    executed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS history_details (
    history_id TEXT PRIMARY KEY REFERENCES request_history(id) ON DELETE CASCADE,
    request_json TEXT NOT NULL DEFAULT '',
    response_json TEXT NOT NULL DEFAULT ''
);

INSERT INTO request_history (id, request_id, method, url, resolved_url, status_code, status_text, duration_ms, size_bytes, pinned, executed_at)
SELECT id, request_id, method, url,
    COALESCE(NULLIF(payload_json, '')::json ->> 'resolvedUrl', ''),
    status_code,
    COALESCE(NULLIF(payload_json, '')::json ->> 'responseStatusText', ''),
    duration_ms, size_bytes, pinned, executed_at
FROM request_history_old;

INSERT INTO history_details (history_id, request_json)
SELECT id, COALESCE(NULLIF(payload_json, '')::json ->> 'requestSnapshot', '')
FROM request_history_old;

DROP TABLE request_history_old;
CREATE INDEX idx_history_pinned_executed ON request_history (pinned, executed_at);

-- +goose Down
DROP INDEX IF EXISTS idx_history_pinned_executed;
DROP TABLE IF EXISTS history_details;
ALTER TABLE request_history ADD COLUMN payload_json TEXT NOT NULL DEFAULT '';
ALTER TABLE request_history DROP COLUMN resolved_url;
ALTER TABLE request_history DROP COLUMN status_text;
CREATE INDEX idx_history_pinned_executed ON request_history (pinned, executed_at);

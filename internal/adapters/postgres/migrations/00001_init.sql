-- +goose Up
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
	collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
	parent_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS requests (
	id TEXT PRIMARY KEY,
	collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
	folder_id TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	method TEXT NOT NULL,
	url TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS request_examples (
	id TEXT PRIMARY KEY,
	request_id TEXT NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	payload_json TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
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
	duration_ms DOUBLE PRECISION NOT NULL,
	size_bytes BIGINT NOT NULL,
	pinned INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL DEFAULT '',
	executed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_settings (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	settings_json TEXT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS user_settings;
DROP TABLE IF EXISTS request_history;
DROP TABLE IF EXISTS schematica_instances;
DROP TABLE IF EXISTS environments;
DROP TABLE IF EXISTS request_examples;
DROP TABLE IF EXISTS requests;
DROP TABLE IF EXISTS folders;
DROP TABLE IF EXISTS collections;

-- +goose Up
CREATE INDEX IF NOT EXISTS idx_history_pinned_executed ON request_history (pinned, executed_at);
CREATE INDEX IF NOT EXISTS idx_requests_collection ON requests (collection_id);
CREATE INDEX IF NOT EXISTS idx_requests_folder ON requests (folder_id);
CREATE INDEX IF NOT EXISTS idx_folders_collection ON folders (collection_id);
CREATE INDEX IF NOT EXISTS idx_examples_request ON request_examples (request_id);

-- +goose Down
DROP INDEX IF EXISTS idx_examples_request;
DROP INDEX IF EXISTS idx_folders_collection;
DROP INDEX IF EXISTS idx_requests_folder;
DROP INDEX IF EXISTS idx_requests_collection;
DROP INDEX IF EXISTS idx_history_pinned_executed;

-- The cleanuparr kind (decision 0191): the folder of its own databases, which Rackward opens read-only.

-- +goose Up
ALTER TABLE media_source ADD COLUMN db TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE media_source DROP COLUMN db;

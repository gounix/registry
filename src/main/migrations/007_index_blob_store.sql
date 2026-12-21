-- +goose Up
CREATE INDEX IF NOT EXISTS blob_name ON blob_store (name);

-- +goose Down
DROP INDEX IF EXISTS blob_name ON blob_store;


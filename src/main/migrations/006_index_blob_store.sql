-- +goose Up
CREATE INDEX IF NOT EXISTS blob_digest ON blob_store (digest);

-- +goose Down
DROP INDEX IF EXISTS blob_digest ON blob_store;


-- +goose Up
ALTER TABLE catalog ADD COLUMN pushcount int DEFAULT 1;

-- +goose Down
ALTER TABLE catalog DROP COLUMN pushcount;


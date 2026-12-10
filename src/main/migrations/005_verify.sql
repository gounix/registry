-- +goose Up
CREATE TABLE IF NOT EXISTS verify (
    id int NOT NULL AUTO_INCREMENT,
    ts datetime DEFAULT CURRENT_TIMESTAMP,
    message text,
    PRIMARY KEY(id)
);

-- +goose Down
DROP TABLE IF EXISTS verify;


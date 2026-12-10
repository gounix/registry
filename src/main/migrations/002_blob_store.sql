-- +goose Up
CREATE TABLE IF NOT EXISTS blob_store (
    id int NOT NULL AUTO_INCREMENT,
    name text,
    digest varchar(80),
    data LONGBLOB,
    mediatype varchar(80),
    ts datetime DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(id)
);

-- +goose Down
DROP TABLE IF EXISTS blob_store;


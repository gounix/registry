-- +goose Up
CREATE TABLE IF NOT EXISTS catalog (
    id int NOT NULL AUTO_INCREMENT,
    name text,
    tag text,
    digest varchar(80),
    lastpull datetime DEFAULT CURRENT_TIMESTAMP,
    lastpush datetime DEFAULT CURRENT_TIMESTAMP,
    pullcount int DEFAULT 0,
    PRIMARY KEY(id),
    UNIQUE(name, tag)
);

-- +goose Down
DROP TABLE IF EXISTS catalog;


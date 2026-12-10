-- +goose Up
CREATE TABLE IF NOT EXISTS garbagecollector (
    id int NOT NULL AUTO_INCREMENT,
    ts datetime DEFAULT CURRENT_TIMESTAMP,
    message text,
    PRIMARY KEY(id)
);

-- +goose Down
DROP TABLE IF EXISTS garbagecollector;


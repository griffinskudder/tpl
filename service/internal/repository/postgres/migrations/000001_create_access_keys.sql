-- +goose Up
CREATE TABLE access_keys (
    name       TEXT        PRIMARY KEY,
    key_hash   TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE access_keys;

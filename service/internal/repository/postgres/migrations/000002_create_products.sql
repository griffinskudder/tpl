-- +goose Up
CREATE TABLE products (
    id                UUID        PRIMARY KEY,
    name              TEXT        NOT NULL,
    price             BIGINT      NOT NULL DEFAULT 0,
    price_additional  BIGINT      NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ
);

-- +goose Down
DROP TABLE products;

-- +goose Up
CREATE TABLE customers (
    id                            UUID        PRIMARY KEY,
    subject                       TEXT        UNIQUE,
    invitation                    TEXT        UNIQUE,
    name                          TEXT        NOT NULL,
    surname                       TEXT        NOT NULL,
    email                         TEXT        NOT NULL,
    phone                         TEXT        NOT NULL,
    -- billing address (all nullable — address may not be set yet)
    billing_address_line1         TEXT,
    billing_address_line2         TEXT,
    billing_address_city          TEXT,
    billing_address_state         TEXT,
    billing_address_postal_code   TEXT,
    billing_address_country       TEXT,
    -- shipping address (all nullable — address may not be set yet)
    shipping_address_line1        TEXT,
    shipping_address_line2        TEXT,
    shipping_address_city         TEXT,
    shipping_address_state        TEXT,
    shipping_address_postal_code  TEXT,
    shipping_address_country      TEXT,
    created_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                    TIMESTAMPTZ
);

-- +goose Down
DROP TABLE customers;

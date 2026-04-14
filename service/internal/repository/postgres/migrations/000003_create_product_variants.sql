-- +goose Up
CREATE TABLE product_variants (
    id              UUID        PRIMARY KEY,
    product_id      UUID        NOT NULL REFERENCES products(id),
    name            TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ
);

CREATE INDEX idx_product_variants_product_id ON product_variants(product_id);

-- +goose Down
DROP TABLE product_variants;

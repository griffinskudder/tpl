-- +goose Up
CREATE TABLE reservations (
    id                              UUID        PRIMARY KEY,
    customer_id                     UUID        NOT NULL REFERENCES customers(id),
    status                          TEXT        NOT NULL,
    hire_start_date                 DATE        NOT NULL,
    hire_end_date                   DATE        NOT NULL,
    notes                           TEXT,
    -- delivery address snapshotted at reservation creation
    delivery_address_line1          TEXT,
    delivery_address_line2          TEXT,
    delivery_address_city           TEXT,
    delivery_address_state          TEXT,
    delivery_address_postal_code    TEXT,
    delivery_address_country        TEXT,
    cancellation_reason             TEXT,
    -- product (one per reservation)
    product_variant_id              UUID        REFERENCES product_variants(id),
    allocation_status               TEXT        NOT NULL,
    product_name_snapshot           TEXT,
    product_variant_name_snapshot   TEXT,
    price                           BIGINT      NOT NULL DEFAULT 0,
    price_additional                BIGINT      NOT NULL DEFAULT 0,
    total                           BIGINT      NOT NULL DEFAULT 0,
    -- shipment / logistics
    outbound_tracking_reference     TEXT,
    return_tracking_reference       TEXT,
    dispatched_at                   TIMESTAMPTZ,
    delivered_at                    TIMESTAMPTZ,
    return_dispatched_at            TIMESTAMPTZ,
    returned_at                     TIMESTAMPTZ,
    created_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                      TIMESTAMPTZ
);

CREATE INDEX idx_reservations_customer_id ON reservations(customer_id);
CREATE INDEX idx_reservations_status ON reservations(status);
-- Composite index to support date-range availability overlap queries
CREATE INDEX idx_reservations_hire_dates ON reservations(hire_start_date, hire_end_date);
CREATE INDEX idx_reservations_variant_id ON reservations(product_variant_id);

-- +goose Down
DROP TABLE reservations;

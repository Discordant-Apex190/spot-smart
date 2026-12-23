-- +goose Up
CREATE TABLE payments (
    payment_id     TEXT PRIMARY KEY,
    merchant_id    TEXT NOT NULL REFERENCES merchants (merchant_id),
    location_id    TEXT NOT NULL,
    order_id       TEXT,
    status         TEXT NOT NULL,
    amount_cents   BIGINT NOT NULL,
    tip_cents      BIGINT NOT NULL DEFAULT 0,
    total_cents    BIGINT NOT NULL,
    refunded_cents BIGINT NOT NULL DEFAULT 0,
    currency       TEXT NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL,
);

CREATE INDEX idx_payments_merchant_created
    ON payments (merchant_id, created_at);

-- +goose Down
DROP TABLE payments;
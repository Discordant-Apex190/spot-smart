-- +goose Up
CREATE TABLE merchants (
    merchant_id      TEXT PRIMARY KEY,
    business_name    TEXT,
    status           TEXT NOT NULL,
    currency         TEXT NOT NULL,
    main_location_id TEXT,
    timezone         TEXT NOT NULL DEFAULT 'America/New_York',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE merchants;

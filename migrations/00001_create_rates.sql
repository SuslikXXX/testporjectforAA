-- +goose Up
CREATE TABLE IF NOT EXISTS rates (
    id         BIGSERIAL     PRIMARY KEY,
    ask_price  NUMERIC(20,8) NOT NULL,
    bid_price  NUMERIC(20,8) NOT NULL,
    method     TEXT          NOT NULL,
    timestamp  BIGINT        NOT NULL,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX idx_rates_created_at ON rates (created_at DESC);
CREATE INDEX idx_rates_timestamp  ON rates (timestamp DESC);

-- +goose Down
DROP TABLE IF EXISTS rates;

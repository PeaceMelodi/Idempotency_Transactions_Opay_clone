CREATE TABLE idempotency_keys (
    idempotency_key_value TEXT PRIMARY KEY,
    transfer_id UUID NOT NULL REFERENCES transfers(transfer_id),
    idempotency_key_created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
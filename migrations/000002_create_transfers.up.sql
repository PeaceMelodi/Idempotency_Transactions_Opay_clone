CREATE TABLE transfers (
    transfer_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_account_id UUID NOT NULL REFERENCES accounts(account_id),
    receiver_account_id UUID NOT NULL REFERENCES accounts(account_id),
    transfer_amount_in_kobo BIGINT NOT NULL CHECK (transfer_amount_in_kobo > 0),
    transfer_created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (sender_account_id <> receiver_account_id)
);
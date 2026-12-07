CREATE TABLE accounts (
    account_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_holder_name TEXT NOT NULL,
    account_balance_in_kobo BIGINT NOT NULL CHECK (account_balance_in_kobo >= 0),
    account_created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
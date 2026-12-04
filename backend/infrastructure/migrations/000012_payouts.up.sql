CREATE TABLE payout_accounts (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id   UUID        NOT NULL REFERENCES users (id),
    bank_name      TEXT        NOT NULL,
    account_name   TEXT        NOT NULL,
    account_number TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payout_accounts_organizer_idx ON payout_accounts (organizer_id);

CREATE TYPE payout_status AS ENUM ('pending', 'approved', 'rejected');

CREATE TABLE payout_requests (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id      UUID          NOT NULL REFERENCES users (id),
    payout_account_id UUID          NOT NULL REFERENCES payout_accounts (id),
    amount_cents      BIGINT        NOT NULL CHECK (amount_cents > 0),
    status            payout_status NOT NULL DEFAULT 'pending',
    admin_notes       TEXT          NOT NULL DEFAULT '',
    reviewed_by       UUID REFERENCES users (id),
    reviewed_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX payout_requests_organizer_idx ON payout_requests (organizer_id, status);
CREATE INDEX payout_requests_status_idx ON payout_requests (status);

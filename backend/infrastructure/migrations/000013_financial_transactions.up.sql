CREATE TYPE transaction_type AS ENUM ('sale', 'platform_fee', 'payout');

-- Signed ledger per organizer: sales credit, platform fees and payouts debit.
CREATE TABLE financial_transactions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id      UUID             NOT NULL REFERENCES users (id),
    type              transaction_type NOT NULL,
    amount_cents      BIGINT           NOT NULL,
    booking_id        UUID REFERENCES bookings (id),
    payout_request_id UUID REFERENCES payout_requests (id),
    created_at        TIMESTAMPTZ      NOT NULL DEFAULT now(),
    CHECK (
        (type = 'sale' AND amount_cents >= 0 AND booking_id IS NOT NULL) OR
        (type = 'platform_fee' AND amount_cents <= 0 AND booking_id IS NOT NULL) OR
        (type = 'payout' AND amount_cents < 0 AND payout_request_id IS NOT NULL)
    )
);

CREATE INDEX financial_transactions_organizer_idx ON financial_transactions (organizer_id, created_at DESC);
CREATE UNIQUE INDEX financial_transactions_booking_type_idx
    ON financial_transactions (booking_id, type) WHERE booking_id IS NOT NULL;
CREATE UNIQUE INDEX financial_transactions_payout_idx
    ON financial_transactions (payout_request_id) WHERE payout_request_id IS NOT NULL;

CREATE TYPE payment_method AS ENUM ('online_simulated', 'cash');
CREATE TYPE payment_status AS ENUM ('pending', 'succeeded', 'failed');

CREATE TABLE payments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id   UUID           NOT NULL REFERENCES bookings (id),
    method       payment_method NOT NULL,
    status       payment_status NOT NULL,
    amount_cents BIGINT         NOT NULL CHECK (amount_cents >= 0),
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ    NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX payments_one_active_per_booking_idx
    ON payments (booking_id) WHERE status IN ('pending', 'succeeded');

CREATE TYPE ticket_status AS ENUM ('valid', 'used', 'cancelled');

CREATE TABLE tickets (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number         TEXT          NOT NULL UNIQUE,
    code           TEXT          NOT NULL UNIQUE,
    booking_id     UUID          NOT NULL REFERENCES bookings (id),
    ticket_type_id UUID          NOT NULL REFERENCES ticket_types (id),
    event_id       UUID          NOT NULL REFERENCES events (id),
    status         ticket_status NOT NULL DEFAULT 'valid',
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE INDEX tickets_booking_idx ON tickets (booking_id);
CREATE INDEX tickets_event_idx ON tickets (event_id);

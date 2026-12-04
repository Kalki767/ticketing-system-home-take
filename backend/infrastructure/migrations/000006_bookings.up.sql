CREATE TYPE booking_channel AS ENUM ('online', 'pos');
CREATE TYPE booking_status AS ENUM ('pending', 'confirmed', 'cancelled');

CREATE TABLE bookings (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reference     TEXT            NOT NULL UNIQUE,
    event_id      UUID            NOT NULL REFERENCES events (id),
    channel       booking_channel NOT NULL,
    attendee_id   UUID REFERENCES users (id),
    sold_by       UUID REFERENCES users (id),
    customer_name TEXT            NOT NULL DEFAULT '',
    status        booking_status  NOT NULL,
    total_cents   BIGINT          NOT NULL CHECK (total_cents >= 0),
    created_at    TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ     NOT NULL DEFAULT now(),
    CHECK (
        (channel = 'online' AND attendee_id IS NOT NULL AND sold_by IS NULL) OR
        (channel = 'pos' AND sold_by IS NOT NULL AND attendee_id IS NULL)
    )
);

CREATE INDEX bookings_attendee_idx ON bookings (attendee_id);
CREATE INDEX bookings_sold_by_idx ON bookings (sold_by);
CREATE INDEX bookings_event_idx ON bookings (event_id);

CREATE TABLE booking_items (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id       UUID   NOT NULL REFERENCES bookings (id),
    ticket_type_id   UUID   NOT NULL REFERENCES ticket_types (id),
    quantity         INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_cents BIGINT NOT NULL CHECK (unit_price_cents >= 0),
    UNIQUE (booking_id, ticket_type_id)
);

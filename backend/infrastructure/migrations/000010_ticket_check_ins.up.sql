CREATE TABLE ticket_check_ins (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id     UUID        NOT NULL UNIQUE REFERENCES tickets (id),
    event_id      UUID        NOT NULL REFERENCES events (id),
    scanner_id    UUID        NOT NULL REFERENCES users (id),
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ticket_check_ins_event_idx ON ticket_check_ins (event_id);

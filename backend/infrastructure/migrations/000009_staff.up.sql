CREATE TABLE staff_accounts (
    user_id      UUID PRIMARY KEY REFERENCES users (id),
    organizer_id UUID NOT NULL REFERENCES users (id)
);

CREATE INDEX staff_accounts_organizer_idx ON staff_accounts (organizer_id);

CREATE TABLE event_staff (
    event_id UUID NOT NULL REFERENCES events (id),
    user_id  UUID NOT NULL REFERENCES users (id),
    PRIMARY KEY (event_id, user_id)
);

CREATE INDEX event_staff_user_idx ON event_staff (user_id);

CREATE TYPE event_category AS ENUM ('concert', 'conference', 'workshop', 'sports', 'other');
CREATE TYPE event_status AS ENUM ('draft', 'published', 'cancelled');

CREATE TABLE events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID           NOT NULL REFERENCES users (id),
    title        TEXT           NOT NULL,
    description  TEXT           NOT NULL DEFAULT '',
    category     event_category NOT NULL,
    venue        TEXT           NOT NULL,
    starts_at    TIMESTAMPTZ    NOT NULL,
    ends_at      TIMESTAMPTZ    NOT NULL,
    image_url    TEXT           NOT NULL DEFAULT '',
    status       event_status   NOT NULL DEFAULT 'draft',
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ    NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE INDEX events_organizer_idx ON events (organizer_id);
CREATE INDEX events_status_starts_idx ON events (status, starts_at);

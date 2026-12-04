CREATE TABLE ticket_types (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id         UUID        NOT NULL REFERENCES events (id),
    name             TEXT        NOT NULL,
    price_cents      BIGINT      NOT NULL CHECK (price_cents >= 0),
    total_quantity   INTEGER     NOT NULL CHECK (total_quantity > 0),
    sold_quantity    INTEGER     NOT NULL DEFAULT 0 CHECK (sold_quantity >= 0),
    sale_starts_at   TIMESTAMPTZ NOT NULL,
    sale_ends_at     TIMESTAMPTZ NOT NULL,
    max_per_purchase INTEGER     NOT NULL CHECK (max_per_purchase > 0),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (sold_quantity <= total_quantity),
    CHECK (sale_ends_at > sale_starts_at)
);

CREATE UNIQUE INDEX ticket_types_event_name_idx ON ticket_types (event_id, lower(name));

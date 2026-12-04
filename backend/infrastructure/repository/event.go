package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
	"ticketing/shared"
)

const eventColumns = `id, organizer_id, title, description, category, venue, starts_at, ends_at, image_url, status, created_at, updated_at`

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, e *domain.Event) error {
	return database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO events (organizer_id, title, description, category, venue, starts_at, ends_at, image_url, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id, created_at, updated_at`,
		e.OrganizerID, e.Title, e.Description, e.Category, e.Venue, e.StartsAt, e.EndsAt, e.ImageURL, e.Status,
	).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *EventRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e, err := scanEvent(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT `+eventColumns+` FROM events WHERE id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("event not found")
	}
	return e, err
}

func (r *EventRepository) Update(ctx context.Context, e *domain.Event) error {
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`UPDATE events
		 SET title = $2, description = $3, category = $4, venue = $5, starts_at = $6,
		     ends_at = $7, image_url = $8, status = $9, updated_at = now()
		 WHERE id = $1
		 RETURNING updated_at`,
		e.ID, e.Title, e.Description, e.Category, e.Venue, e.StartsAt, e.EndsAt, e.ImageURL, e.Status,
	).Scan(&e.UpdatedAt)
	if isNoRows(err) {
		return shared.NotFound("event not found")
	}
	return err
}

func (r *EventRepository) List(ctx context.Context, q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.Event]{Page: page}

	var f filter
	if q.OrganizerID != nil {
		f.add("organizer_id = ?", *q.OrganizerID)
	}
	if q.Status != "" {
		f.add("status = ?", q.Status)
	}
	if q.Search != "" {
		f.add("strpos(lower(title), lower(?)) > 0", q.Search)
	}
	if q.Category != "" {
		f.add("category = ?", q.Category)
	}
	if q.From != nil {
		f.add("starts_at >= ?", *q.From)
	}
	if q.To != nil {
		f.add("starts_at < ?", *q.To)
	}
	if q.UpcomingOnly {
		f.addRaw("ends_at > now()")
	}

	if err := db.QueryRow(ctx, `SELECT count(*) FROM events`+f.where(), f.args...).Scan(&result.Total); err != nil {
		return result, err
	}

	limitOffset := f.nextPlaceholders(2)
	rows, err := db.Query(ctx,
		`SELECT `+eventColumns+` FROM events`+f.where()+
			` ORDER BY starts_at ASC, id LIMIT `+limitOffset[0]+` OFFSET `+limitOffset[1],
		append(f.args, page.Size, page.Offset())...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *e)
	}
	return result, rows.Err()
}

func scanEvent(row pgx.Row) (*domain.Event, error) {
	var e domain.Event
	err := row.Scan(&e.ID, &e.OrganizerID, &e.Title, &e.Description, &e.Category, &e.Venue,
		&e.StartsAt, &e.EndsAt, &e.ImageURL, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

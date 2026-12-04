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

const ticketViewFrom = `
	FROM tickets t
	JOIN bookings b ON b.id = t.booking_id
	JOIN events e ON e.id = t.event_id
	JOIN ticket_types tt ON tt.id = t.ticket_type_id`

const ticketViewSelect = `
	SELECT t.id, t.number, t.code, t.booking_id, t.ticket_type_id, t.event_id, t.status, t.created_at,
	       b.reference, e.title, e.venue, e.starts_at, tt.name, e.organizer_id, b.attendee_id, b.sold_by` + ticketViewFrom

type TicketRepository struct {
	pool *pgxpool.Pool
}

func NewTicketRepository(pool *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{pool: pool}
}

func (r *TicketRepository) CreateMany(ctx context.Context, tickets []domain.Ticket) error {
	db := database.Executor(ctx, r.pool)
	for i := range tickets {
		t := &tickets[i]
		err := db.QueryRow(ctx,
			`INSERT INTO tickets (number, code, booking_id, ticket_type_id, event_id)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id, status, created_at`,
			t.Number, t.Code, t.BookingID, t.TicketTypeID, t.EventID,
		).Scan(&t.ID, &t.Status, &t.CreatedAt)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *TicketRepository) List(ctx context.Context, q domain.TicketQuery, page shared.Page) (shared.Paged[domain.TicketView], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.TicketView]{Page: page}

	var f filter
	if q.AttendeeID != nil {
		f.add("b.attendee_id = ?", *q.AttendeeID)
	}
	if q.SoldBy != nil {
		f.add("b.sold_by = ?", *q.SoldBy)
	}
	if q.OrganizerID != nil {
		f.add("e.organizer_id = ?", *q.OrganizerID)
	}
	if q.BookingID != nil {
		f.add("t.booking_id = ?", *q.BookingID)
	}

	if err := db.QueryRow(ctx, `SELECT count(*)`+ticketViewFrom+f.where(), f.args...).Scan(&result.Total); err != nil {
		return result, err
	}

	limitOffset := f.nextPlaceholders(2)
	rows, err := db.Query(ctx,
		ticketViewSelect+f.where()+` ORDER BY t.created_at DESC, t.number LIMIT `+limitOffset[0]+` OFFSET `+limitOffset[1],
		append(f.args, page.Size, page.Offset())...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		v, err := scanTicketView(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *v)
	}
	return result, rows.Err()
}

func (r *TicketRepository) FindView(ctx context.Context, id uuid.UUID) (*domain.TicketView, error) {
	v, err := scanTicketView(database.Executor(ctx, r.pool).QueryRow(ctx, ticketViewSelect+` WHERE t.id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("ticket not found")
	}
	return v, err
}

func (r *TicketRepository) FindViewByCode(ctx context.Context, code string) (*domain.TicketView, error) {
	v, err := scanTicketView(database.Executor(ctx, r.pool).QueryRow(ctx, ticketViewSelect+` WHERE t.code = $1`, code))
	if isNoRows(err) {
		return nil, shared.NotFound("ticket not recognised")
	}
	return v, err
}

func scanTicketView(row pgx.Row) (*domain.TicketView, error) {
	var v domain.TicketView
	err := row.Scan(&v.ID, &v.Number, &v.Code, &v.BookingID, &v.TicketTypeID, &v.EventID, &v.Status, &v.CreatedAt,
		&v.BookingReference, &v.EventTitle, &v.Venue, &v.StartsAt, &v.TicketTypeName, &v.OrganizerID, &v.AttendeeID, &v.SoldBy)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

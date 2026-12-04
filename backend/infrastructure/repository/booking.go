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

const bookingSelect = `
	SELECT b.id, b.reference, b.event_id, e.title, e.organizer_id, b.channel, b.attendee_id, b.sold_by,
	       b.customer_name, b.status, b.total_cents, b.created_at, b.updated_at
	FROM bookings b
	JOIN events e ON e.id = b.event_id`

type BookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{pool: pool}
}

func (r *BookingRepository) Create(ctx context.Context, b *domain.Booking) error {
	db := database.Executor(ctx, r.pool)
	err := db.QueryRow(ctx,
		`INSERT INTO bookings (reference, event_id, channel, attendee_id, sold_by, customer_name, status, total_cents)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, created_at, updated_at`,
		b.Reference, b.EventID, b.Channel, b.AttendeeID, b.SoldBy, b.CustomerName, b.Status, b.TotalCents,
	).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return err
	}
	for i := range b.Items {
		item := &b.Items[i]
		item.BookingID = b.ID
		err := db.QueryRow(ctx,
			`INSERT INTO booking_items (booking_id, ticket_type_id, quantity, unit_price_cents)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			item.BookingID, item.TicketTypeID, item.Quantity, item.UnitPriceCents,
		).Scan(&item.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *BookingRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	db := database.Executor(ctx, r.pool)
	b, err := scanBooking(db.QueryRow(ctx, bookingSelect+` WHERE b.id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("booking not found")
	}
	if err != nil {
		return nil, err
	}
	if b.Items, err = r.items(ctx, db, id); err != nil {
		return nil, err
	}
	payment, err := scanPayment(db.QueryRow(ctx,
		`SELECT `+paymentColumns+` FROM payments WHERE booking_id = $1 ORDER BY created_at DESC LIMIT 1`, id))
	if err != nil && !isNoRows(err) {
		return nil, err
	}
	b.Payment = payment
	return b, nil
}

func (r *BookingRepository) List(ctx context.Context, q domain.BookingQuery, page shared.Page) (shared.Paged[domain.Booking], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.Booking]{Page: page}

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
	if q.Channel != "" {
		f.add("b.channel = ?", q.Channel)
	}

	if err := db.QueryRow(ctx,
		`SELECT count(*) FROM bookings b JOIN events e ON e.id = b.event_id`+f.where(), f.args...,
	).Scan(&result.Total); err != nil {
		return result, err
	}

	limitOffset := f.nextPlaceholders(2)
	rows, err := db.Query(ctx,
		bookingSelect+f.where()+` ORDER BY b.created_at DESC, b.id LIMIT `+limitOffset[0]+` OFFSET `+limitOffset[1],
		append(f.args, page.Size, page.Offset())...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *b)
	}
	return result, rows.Err()
}

func (r *BookingRepository) Transition(ctx context.Context, id uuid.UUID, from, to domain.BookingStatus) error {
	tag, err := database.Executor(ctx, r.pool).Exec(ctx,
		`UPDATE bookings SET status = $3, updated_at = now() WHERE id = $1 AND status = $2`, id, from, to)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return shared.Conflict("booking status has changed")
	}
	return nil
}

func (r *BookingRepository) items(ctx context.Context, db database.DBTX, bookingID uuid.UUID) ([]domain.BookingItem, error) {
	rows, err := db.Query(ctx,
		`SELECT i.id, i.booking_id, i.ticket_type_id, t.name, i.quantity, i.unit_price_cents
		 FROM booking_items i
		 JOIN ticket_types t ON t.id = i.ticket_type_id
		 WHERE i.booking_id = $1
		 ORDER BY t.name`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.BookingItem
	for rows.Next() {
		var it domain.BookingItem
		if err := rows.Scan(&it.ID, &it.BookingID, &it.TicketTypeID, &it.TicketTypeName, &it.Quantity, &it.UnitPriceCents); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func scanBooking(row pgx.Row) (*domain.Booking, error) {
	var b domain.Booking
	err := row.Scan(&b.ID, &b.Reference, &b.EventID, &b.EventTitle, &b.OrganizerID, &b.Channel, &b.AttendeeID,
		&b.SoldBy, &b.CustomerName, &b.Status, &b.TotalCents, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

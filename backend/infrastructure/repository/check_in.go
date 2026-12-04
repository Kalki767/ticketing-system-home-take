package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
	"ticketing/shared"
)

const checkInFrom = `
	FROM ticket_check_ins c
	JOIN tickets t ON t.id = c.ticket_id
	JOIN ticket_types tt ON tt.id = t.ticket_type_id
	JOIN users u ON u.id = c.scanner_id
	JOIN events e ON e.id = c.event_id`

const checkInSelect = `
	SELECT c.id, c.ticket_id, t.number, tt.name, c.event_id, c.scanner_id, u.full_name, c.checked_in_at` + checkInFrom

type CheckInRepository struct {
	pool *pgxpool.Pool
}

func NewCheckInRepository(pool *pgxpool.Pool) *CheckInRepository {
	return &CheckInRepository{pool: pool}
}

func (r *CheckInRepository) Record(ctx context.Context, ticketID, scannerID uuid.UUID) (time.Time, bool, error) {
	var at time.Time
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`WITH used AS (
			UPDATE tickets SET status = 'used' WHERE id = $1 AND status = 'valid' RETURNING id, event_id
		)
		INSERT INTO ticket_check_ins (ticket_id, event_id, scanner_id)
		SELECT id, event_id, $2 FROM used
		RETURNING checked_in_at`, ticketID, scannerID).Scan(&at)
	if isNoRows(err) {
		return time.Time{}, false, nil
	}
	return at, err == nil, err
}

func (r *CheckInRepository) FindByTicket(ctx context.Context, ticketID uuid.UUID) (*domain.CheckIn, error) {
	c, err := scanCheckIn(database.Executor(ctx, r.pool).QueryRow(ctx, checkInSelect+` WHERE c.ticket_id = $1`, ticketID))
	if isNoRows(err) {
		return nil, shared.NotFound("check-in not found")
	}
	return c, err
}

func (r *CheckInRepository) List(ctx context.Context, q domain.CheckInQuery, page shared.Page) (shared.Paged[domain.CheckIn], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.CheckIn]{Page: page}

	var f filter
	if q.EventID != nil {
		f.add("c.event_id = ?", *q.EventID)
	}
	if q.AssignedTo != nil {
		f.add("c.event_id IN (SELECT event_id FROM event_staff WHERE user_id = ?)", *q.AssignedTo)
	}
	if q.OrganizerID != nil {
		f.add("e.organizer_id = ?", *q.OrganizerID)
	}

	if err := db.QueryRow(ctx, `SELECT count(*)`+checkInFrom+f.where(), f.args...).Scan(&result.Total); err != nil {
		return result, err
	}

	limitOffset := f.nextPlaceholders(2)
	rows, err := db.Query(ctx,
		checkInSelect+f.where()+` ORDER BY c.checked_in_at DESC, c.id LIMIT `+limitOffset[0]+` OFFSET `+limitOffset[1],
		append(f.args, page.Size, page.Offset())...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		c, err := scanCheckIn(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, *c)
	}
	return result, rows.Err()
}

func scanCheckIn(row pgx.Row) (*domain.CheckIn, error) {
	var c domain.CheckIn
	err := row.Scan(&c.ID, &c.TicketID, &c.TicketNumber, &c.TicketTypeName, &c.EventID, &c.ScannerID, &c.ScannerName, &c.CheckedInAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

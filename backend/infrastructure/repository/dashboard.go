package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
)

type DashboardRepository struct {
	pool *pgxpool.Pool
}

func NewDashboardRepository(pool *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{pool: pool}
}

func (r *DashboardRepository) SalesTotals(ctx context.Context, organizerID *uuid.UUID) (domain.SalesTotals, error) {
	var totals domain.SalesTotals
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT
			(SELECT count(*) FROM events WHERE $1::uuid IS NULL OR organizer_id = $1),
			(SELECT count(*) FROM tickets t JOIN events e ON e.id = t.event_id
			 WHERE $1::uuid IS NULL OR e.organizer_id = $1)`, organizerID,
	).Scan(&totals.Events, &totals.TicketsSold)
	return totals, err
}

func (r *DashboardRepository) PayoutCounts(ctx context.Context, organizerID *uuid.UUID) (domain.PayoutCounts, error) {
	var c domain.PayoutCounts
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT
			count(*) FILTER (WHERE status = 'pending'),
			count(*) FILTER (WHERE status = 'approved'),
			count(*) FILTER (WHERE status = 'rejected')
		 FROM payout_requests WHERE $1::uuid IS NULL OR organizer_id = $1`, organizerID,
	).Scan(&c.Pending, &c.Approved, &c.Rejected)
	return c, err
}

func (r *DashboardRepository) ActiveOrganizers(ctx context.Context) (int, error) {
	var n int
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT count(*) FROM users WHERE role = 'organizer' AND status = 'active'`).Scan(&n)
	return n, err
}

func (r *DashboardRepository) Attendee(ctx context.Context, userID uuid.UUID) (domain.AttendeeDashboard, error) {
	var d domain.AttendeeDashboard
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT
			(SELECT count(*) FROM bookings WHERE attendee_id = $1),
			(SELECT count(*) FROM tickets t JOIN bookings b ON b.id = t.booking_id WHERE b.attendee_id = $1)`, userID,
	).Scan(&d.Bookings, &d.Tickets)
	return d, err
}

func (r *DashboardRepository) POS(ctx context.Context, userID uuid.UUID) (domain.POSDashboard, error) {
	var d domain.POSDashboard
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT
			(SELECT count(*) FROM bookings WHERE sold_by = $1),
			(SELECT count(*) FROM tickets t JOIN bookings b ON b.id = t.booking_id WHERE b.sold_by = $1),
			(SELECT COALESCE(SUM(total_cents), 0)::bigint FROM bookings WHERE sold_by = $1 AND status = 'confirmed')`, userID,
	).Scan(&d.Sales, &d.TicketsSold, &d.CashCents)
	return d, err
}

func (r *DashboardRepository) Scanner(ctx context.Context, userID uuid.UUID) (domain.ScannerDashboard, error) {
	var d domain.ScannerDashboard
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT
			(SELECT count(*) FROM event_staff WHERE user_id = $1),
			(SELECT count(*) FROM ticket_check_ins WHERE scanner_id = $1)`, userID,
	).Scan(&d.AssignedEvents, &d.CheckIns)
	return d, err
}

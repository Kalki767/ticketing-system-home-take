package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/domain"
	"ticketing/infrastructure/database"
	"ticketing/shared"
)

const summaryColumns = `
	COALESCE(SUM(ft.amount_cents) FILTER (WHERE ft.type = 'sale'), 0)::bigint,
	COALESCE(SUM(ft.amount_cents) FILTER (WHERE ft.type = 'sale' AND b.channel = 'online'), 0)::bigint,
	COALESCE(SUM(ft.amount_cents) FILTER (WHERE ft.type = 'sale' AND b.channel = 'pos'), 0)::bigint,
	COALESCE(-SUM(ft.amount_cents) FILTER (WHERE ft.type = 'platform_fee'), 0)::bigint,
	COALESCE(-SUM(ft.amount_cents) FILTER (WHERE ft.type = 'payout'), 0)::bigint`

type LedgerRepository struct {
	pool *pgxpool.Pool
}

func NewLedgerRepository(pool *pgxpool.Pool) *LedgerRepository {
	return &LedgerRepository{pool: pool}
}

func (r *LedgerRepository) RecordSale(ctx context.Context, organizerID, bookingID uuid.UUID, grossCents, feeCents int64) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`INSERT INTO financial_transactions (organizer_id, type, amount_cents, booking_id)
		 VALUES ($1, 'sale', $2, $3), ($1, 'platform_fee', $4, $3)`,
		organizerID, grossCents, bookingID, -feeCents)
	return err
}

func (r *LedgerRepository) RecordPayout(ctx context.Context, organizerID, payoutRequestID uuid.UUID, amountCents int64) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`INSERT INTO financial_transactions (organizer_id, type, amount_cents, payout_request_id)
		 VALUES ($1, 'payout', $2, $3)`, organizerID, -amountCents, payoutRequestID)
	return err
}

func (r *LedgerRepository) Summary(ctx context.Context, organizerID *uuid.UUID) (domain.FinanceSummary, error) {
	db := database.Executor(ctx, r.pool)
	var s domain.FinanceSummary
	err := db.QueryRow(ctx,
		`SELECT`+summaryColumns+`
		 FROM financial_transactions ft
		 LEFT JOIN bookings b ON b.id = ft.booking_id
		 WHERE ($1::uuid IS NULL OR ft.organizer_id = $1)`, organizerID,
	).Scan(&s.GrossCents, &s.OnlineCents, &s.POSCents, &s.PlatformFeeCents, &s.PaidOutCents)
	if err != nil {
		return s, err
	}
	err = db.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0)::bigint FROM payout_requests
		 WHERE status = 'pending' AND ($1::uuid IS NULL OR organizer_id = $1)`, organizerID,
	).Scan(&s.PendingPayoutCents)
	return s, err
}

func (r *LedgerRepository) Transactions(ctx context.Context, organizerID uuid.UUID, page shared.Page) (shared.Paged[domain.Transaction], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.Transaction]{Page: page}

	if err := db.QueryRow(ctx,
		`SELECT count(*) FROM financial_transactions WHERE organizer_id = $1`, organizerID,
	).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := db.Query(ctx,
		`SELECT ft.id, ft.organizer_id, ft.type, ft.amount_cents, ft.booking_id, COALESCE(b.reference, ''),
		        ft.payout_request_id, ft.created_at
		 FROM financial_transactions ft
		 LEFT JOIN bookings b ON b.id = ft.booking_id
		 WHERE ft.organizer_id = $1
		 ORDER BY ft.created_at DESC, ft.id
		 LIMIT $2 OFFSET $3`, organizerID, page.Size, page.Offset())
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.OrganizerID, &t.Type, &t.AmountCents, &t.BookingID, &t.BookingReference,
			&t.PayoutRequestID, &t.CreatedAt); err != nil {
			return result, err
		}
		result.Items = append(result.Items, t)
	}
	return result, rows.Err()
}

func (r *LedgerRepository) OrganizerBalances(ctx context.Context, page shared.Page) (shared.Paged[domain.OrganizerBalance], error) {
	db := database.Executor(ctx, r.pool)
	result := shared.Paged[domain.OrganizerBalance]{Page: page}

	if err := db.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'organizer' AND status = 'active'`).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := db.Query(ctx,
		`SELECT p.user_id, p.organization_name,`+summaryColumns+`,
		        (SELECT COALESCE(SUM(r.amount_cents), 0)::bigint FROM payout_requests r
		         WHERE r.organizer_id = p.user_id AND r.status = 'pending')
		 FROM organizer_profiles p
		 JOIN users u ON u.id = p.user_id AND u.status = 'active'
		 LEFT JOIN financial_transactions ft ON ft.organizer_id = p.user_id
		 LEFT JOIN bookings b ON b.id = ft.booking_id
		 GROUP BY p.user_id, p.organization_name
		 ORDER BY p.organization_name, p.user_id
		 LIMIT $1 OFFSET $2`, page.Size, page.Offset())
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var o domain.OrganizerBalance
		s := &o.Summary
		if err := rows.Scan(&o.OrganizerID, &o.OrganizationName, &s.GrossCents, &s.OnlineCents, &s.POSCents,
			&s.PlatformFeeCents, &s.PaidOutCents, &s.PendingPayoutCents); err != nil {
			return result, err
		}
		result.Items = append(result.Items, o)
	}
	return result, rows.Err()
}

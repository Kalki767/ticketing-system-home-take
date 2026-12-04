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

const paymentColumns = `id, booking_id, method, status, amount_cents, created_at, updated_at`

type PaymentRepository struct {
	pool *pgxpool.Pool
}

func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{pool: pool}
}

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO payments (booking_id, method, status, amount_cents)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at, updated_at`,
		p.BookingID, p.Method, p.Status, p.AmountCents,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if isUniqueViolation(err) {
		return shared.Conflict("booking already has an active payment")
	}
	return err
}

func (r *PaymentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	p, err := scanPayment(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT `+paymentColumns+` FROM payments WHERE id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("payment not found")
	}
	return p, err
}

func (r *PaymentRepository) Settle(ctx context.Context, id uuid.UUID, to domain.PaymentStatus) error {
	tag, err := database.Executor(ctx, r.pool).Exec(ctx,
		`UPDATE payments SET status = $2, updated_at = now() WHERE id = $1 AND status = 'pending'`, id, to)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return shared.Conflict("payment has already been processed")
	}
	return nil
}

func (r *PaymentRepository) FailPending(ctx context.Context, bookingID uuid.UUID) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`UPDATE payments SET status = 'failed', updated_at = now() WHERE booking_id = $1 AND status = 'pending'`, bookingID)
	return err
}

func scanPayment(row pgx.Row) (*domain.Payment, error) {
	var p domain.Payment
	err := row.Scan(&p.ID, &p.BookingID, &p.Method, &p.Status, &p.AmountCents, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

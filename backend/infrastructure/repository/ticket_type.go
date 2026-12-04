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

const ticketTypeColumns = `id, event_id, name, price_cents, total_quantity, sold_quantity,
	sale_starts_at, sale_ends_at, max_per_purchase, created_at, updated_at`

type TicketTypeRepository struct {
	pool *pgxpool.Pool
}

func NewTicketTypeRepository(pool *pgxpool.Pool) *TicketTypeRepository {
	return &TicketTypeRepository{pool: pool}
}

func (r *TicketTypeRepository) Create(ctx context.Context, t *domain.TicketType) error {
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`INSERT INTO ticket_types (event_id, name, price_cents, total_quantity, sale_starts_at, sale_ends_at, max_per_purchase)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, sold_quantity, created_at, updated_at`,
		t.EventID, t.Name, t.PriceCents, t.TotalQuantity, t.SaleStartsAt, t.SaleEndsAt, t.MaxPerPurchase,
	).Scan(&t.ID, &t.SoldQuantity, &t.CreatedAt, &t.UpdatedAt)
	if isUniqueViolation(err) {
		return shared.Conflict("this event already has a ticket type with that name")
	}
	return err
}

func (r *TicketTypeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.TicketType, error) {
	t, err := scanTicketType(database.Executor(ctx, r.pool).QueryRow(ctx,
		`SELECT `+ticketTypeColumns+` FROM ticket_types WHERE id = $1`, id))
	if isNoRows(err) {
		return nil, shared.NotFound("ticket type not found")
	}
	return t, err
}

func (r *TicketTypeRepository) ListByEvent(ctx context.Context, eventID uuid.UUID) ([]domain.TicketType, error) {
	rows, err := database.Executor(ctx, r.pool).Query(ctx,
		`SELECT `+ticketTypeColumns+` FROM ticket_types WHERE event_id = $1 ORDER BY price_cents, name`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []domain.TicketType
	for rows.Next() {
		t, err := scanTicketType(rows)
		if err != nil {
			return nil, err
		}
		types = append(types, *t)
	}
	return types, rows.Err()
}

func (r *TicketTypeRepository) Update(ctx context.Context, t *domain.TicketType) error {
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`UPDATE ticket_types
		 SET name = $2, price_cents = $3, total_quantity = $4, sale_starts_at = $5,
		     sale_ends_at = $6, max_per_purchase = $7, updated_at = now()
		 WHERE id = $1
		 RETURNING updated_at`,
		t.ID, t.Name, t.PriceCents, t.TotalQuantity, t.SaleStartsAt, t.SaleEndsAt, t.MaxPerPurchase,
	).Scan(&t.UpdatedAt)
	switch {
	case isNoRows(err):
		return shared.NotFound("ticket type not found")
	case isUniqueViolation(err):
		return shared.Conflict("this event already has a ticket type with that name")
	case isCheckViolation(err):
		return shared.Conflict("total quantity cannot be lower than tickets already sold")
	}
	return err
}

func scanTicketType(row pgx.Row) (*domain.TicketType, error) {
	var t domain.TicketType
	err := row.Scan(&t.ID, &t.EventID, &t.Name, &t.PriceCents, &t.TotalQuantity, &t.SoldQuantity,
		&t.SaleStartsAt, &t.SaleEndsAt, &t.MaxPerPurchase, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TicketTypeRepository) Reserve(ctx context.Context, id uuid.UUID, quantity int) (int64, error) {
	var price int64
	err := database.Executor(ctx, r.pool).QueryRow(ctx,
		`UPDATE ticket_types
		 SET sold_quantity = sold_quantity + $2, updated_at = now()
		 WHERE id = $1 AND sold_quantity + $2 <= total_quantity
		 RETURNING price_cents`, id, quantity).Scan(&price)
	if isNoRows(err) {
		return 0, shared.Conflict("not enough tickets available")
	}
	return price, err
}

func (r *TicketTypeRepository) Release(ctx context.Context, id uuid.UUID, quantity int) error {
	_, err := database.Executor(ctx, r.pool).Exec(ctx,
		`UPDATE ticket_types SET sold_quantity = sold_quantity - $2, updated_at = now() WHERE id = $1`, id, quantity)
	return err
}

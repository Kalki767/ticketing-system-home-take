package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type TicketType struct {
	ID             uuid.UUID
	EventID        uuid.UUID
	Name           string
	PriceCents     int64
	TotalQuantity  int
	SoldQuantity   int
	SaleStartsAt   time.Time
	SaleEndsAt     time.Time
	MaxPerPurchase int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (t *TicketType) Available() int {
	return t.TotalQuantity - t.SoldQuantity
}

type TicketTypeRepository interface {
	Create(ctx context.Context, t *TicketType) error
	FindByID(ctx context.Context, id uuid.UUID) (*TicketType, error)
	ListByEvent(ctx context.Context, eventID uuid.UUID) ([]TicketType, error)
	Update(ctx context.Context, t *TicketType) error
	// Reserve atomically takes quantity from stock and returns the unit price at that moment.
	Reserve(ctx context.Context, id uuid.UUID, quantity int) (priceCents int64, err error)
	Release(ctx context.Context, id uuid.UUID, quantity int) error
}

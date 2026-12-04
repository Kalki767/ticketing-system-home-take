package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type PaymentMethod string

const (
	MethodOnlineSimulated PaymentMethod = "online_simulated"
	MethodCash            PaymentMethod = "cash"
)

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentFailed    PaymentStatus = "failed"
)

type Payment struct {
	ID          uuid.UUID
	BookingID   uuid.UUID
	Method      PaymentMethod
	Status      PaymentStatus
	AmountCents int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PaymentRepository interface {
	Create(ctx context.Context, p *Payment) error
	FindByID(ctx context.Context, id uuid.UUID) (*Payment, error)
	// Settle moves a pending payment to its final status, failing if it was already settled.
	Settle(ctx context.Context, id uuid.UUID, to PaymentStatus) error
	FailPending(ctx context.Context, bookingID uuid.UUID) error
}

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

const basisPointsDivisor = 10000

// PlatformFee returns the fee on a gross amount, rounded half up to the cent.
func PlatformFee(grossCents int64, basisPoints int) int64 {
	return (grossCents*int64(basisPoints) + basisPointsDivisor/2) / basisPointsDivisor
}

type TransactionType string

const (
	TransactionSale        TransactionType = "sale"
	TransactionPlatformFee TransactionType = "platform_fee"
	TransactionPayout      TransactionType = "payout"
)

type Transaction struct {
	ID               uuid.UUID
	OrganizerID      uuid.UUID
	Type             TransactionType
	AmountCents      int64
	BookingID        *uuid.UUID
	BookingReference string
	PayoutRequestID  *uuid.UUID
	CreatedAt        time.Time
}

type FinanceSummary struct {
	GrossCents         int64
	OnlineCents        int64
	POSCents           int64
	PlatformFeeCents   int64
	PaidOutCents       int64
	PendingPayoutCents int64
}

func (s FinanceSummary) NetCents() int64 { return s.GrossCents - s.PlatformFeeCents }

func (s FinanceSummary) AvailableCents() int64 {
	return s.NetCents() - s.PaidOutCents - s.PendingPayoutCents
}

type OrganizerBalance struct {
	OrganizerID      uuid.UUID
	OrganizationName string
	Summary          FinanceSummary
}

type LedgerRepository interface {
	RecordSale(ctx context.Context, organizerID, bookingID uuid.UUID, grossCents, feeCents int64) error
	RecordPayout(ctx context.Context, organizerID, payoutRequestID uuid.UUID, amountCents int64) error
	// Summary aggregates one organizer, or the whole platform when organizerID is nil.
	Summary(ctx context.Context, organizerID *uuid.UUID) (FinanceSummary, error)
	Transactions(ctx context.Context, organizerID uuid.UUID, page shared.Page) (shared.Paged[Transaction], error)
	OrganizerBalances(ctx context.Context, page shared.Page) (shared.Paged[OrganizerBalance], error)
}

type SettingsRepository interface {
	FeeBasisPoints(ctx context.Context) (int, error)
	SetFeeBasisPoints(ctx context.Context, basisPoints int) error
}

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

type PayoutAccount struct {
	ID            uuid.UUID
	OrganizerID   uuid.UUID
	BankName      string
	AccountName   string
	AccountNumber string
	CreatedAt     time.Time
}

type PayoutStatus string

const (
	PayoutPending  PayoutStatus = "pending"
	PayoutApproved PayoutStatus = "approved"
	PayoutRejected PayoutStatus = "rejected"
)

type PayoutRequest struct {
	ID               uuid.UUID
	OrganizerID      uuid.UUID
	OrganizationName string
	PayoutAccountID  uuid.UUID
	BankName         string
	AccountLast4     string
	AmountCents      int64
	Status           PayoutStatus
	AdminNotes       string
	ReviewedAt       *time.Time
	CreatedAt        time.Time
}

type PayoutQuery struct {
	OrganizerID *uuid.UUID
	Status      PayoutStatus
}

type PayoutRepository interface {
	CreateAccount(ctx context.Context, a *PayoutAccount) error
	ListAccounts(ctx context.Context, organizerID uuid.UUID) ([]PayoutAccount, error)
	FindAccount(ctx context.Context, id uuid.UUID) (*PayoutAccount, error)
	// LockOrganizer serialises balance-affecting operations of one organizer within a transaction.
	LockOrganizer(ctx context.Context, organizerID uuid.UUID) error
	CreateRequest(ctx context.Context, r *PayoutRequest) error
	FindRequest(ctx context.Context, id uuid.UUID) (*PayoutRequest, error)
	ListRequests(ctx context.Context, q PayoutQuery, page shared.Page) (shared.Paged[PayoutRequest], error)
	// Review settles a pending request exactly once and fails if it was already reviewed.
	Review(ctx context.Context, id uuid.UUID, to PayoutStatus, adminID uuid.UUID, notes string) (*PayoutRequest, error)
}

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

type CheckIn struct {
	ID             uuid.UUID
	TicketID       uuid.UUID
	TicketNumber   string
	TicketTypeName string
	EventID        uuid.UUID
	ScannerID      uuid.UUID
	ScannerName    string
	CheckedInAt    time.Time
}

type CheckInQuery struct {
	EventID     *uuid.UUID
	AssignedTo  *uuid.UUID
	OrganizerID *uuid.UUID
}

type CheckInRepository interface {
	// Record marks a valid ticket as used and stores the check-in in one statement.
	// It reports false when the ticket was not valid, e.g. a concurrent scan won.
	Record(ctx context.Context, ticketID, scannerID uuid.UUID) (checkedInAt time.Time, recorded bool, err error)
	FindByTicket(ctx context.Context, ticketID uuid.UUID) (*CheckIn, error)
	List(ctx context.Context, q CheckInQuery, page shared.Page) (shared.Paged[CheckIn], error)
}

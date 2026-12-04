package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

type TicketStatus string

const (
	TicketValid     TicketStatus = "valid"
	TicketUsed      TicketStatus = "used"
	TicketCancelled TicketStatus = "cancelled"
)

type Ticket struct {
	ID           uuid.UUID
	Number       string
	Code         string
	BookingID    uuid.UUID
	TicketTypeID uuid.UUID
	EventID      uuid.UUID
	Status       TicketStatus
	CreatedAt    time.Time
}

type TicketView struct {
	Ticket
	BookingReference string
	EventTitle       string
	Venue            string
	StartsAt         time.Time
	TicketTypeName   string
	OrganizerID      uuid.UUID
	AttendeeID       *uuid.UUID
	SoldBy           *uuid.UUID
}

func (t *TicketView) ViewableBy(p Principal) bool {
	switch {
	case p.Role == RoleAdmin, t.OrganizerID == p.UserID:
		return true
	case t.AttendeeID != nil && *t.AttendeeID == p.UserID:
		return true
	case t.SoldBy != nil && *t.SoldBy == p.UserID:
		return true
	}
	return false
}

type TicketQuery struct {
	AttendeeID  *uuid.UUID
	SoldBy      *uuid.UUID
	OrganizerID *uuid.UUID
	BookingID   *uuid.UUID
}

type TicketRepository interface {
	CreateMany(ctx context.Context, tickets []Ticket) error
	List(ctx context.Context, q TicketQuery, page shared.Page) (shared.Paged[TicketView], error)
	FindView(ctx context.Context, id uuid.UUID) (*TicketView, error)
	FindViewByCode(ctx context.Context, code string) (*TicketView, error)
}

// HeldBy reports whether p is the person the ticket was sold to or the POS account that sold it.
func (t *TicketView) HeldBy(p Principal) bool {
	return (t.AttendeeID != nil && *t.AttendeeID == p.UserID) || (t.SoldBy != nil && *t.SoldBy == p.UserID)
}

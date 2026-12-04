package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

type BookingChannel string

const (
	ChannelOnline BookingChannel = "online"
	ChannelPOS    BookingChannel = "pos"
)

type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
)

type BookingItem struct {
	ID             uuid.UUID
	BookingID      uuid.UUID
	TicketTypeID   uuid.UUID
	TicketTypeName string
	Quantity       int
	UnitPriceCents int64
}

type Booking struct {
	ID           uuid.UUID
	Reference    string
	EventID      uuid.UUID
	EventTitle   string
	OrganizerID  uuid.UUID
	Channel      BookingChannel
	AttendeeID   *uuid.UUID
	SoldBy       *uuid.UUID
	CustomerName string
	Status       BookingStatus
	TotalCents   int64
	Items        []BookingItem
	Payment      *Payment
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (b *Booking) ViewableBy(p Principal) bool {
	switch {
	case p.Role == RoleAdmin, b.OrganizerID == p.UserID:
		return true
	case b.AttendeeID != nil && *b.AttendeeID == p.UserID:
		return true
	case b.SoldBy != nil && *b.SoldBy == p.UserID:
		return true
	}
	return false
}

func (b *Booking) OwnedByAttendee(p Principal) bool {
	return b.AttendeeID != nil && *b.AttendeeID == p.UserID
}

func (b *Booking) EnsurePending() error {
	if b.Status != BookingPending {
		return shared.Conflict("booking is no longer pending")
	}
	return nil
}

type BookingQuery struct {
	AttendeeID  *uuid.UUID
	SoldBy      *uuid.UUID
	OrganizerID *uuid.UUID
	Channel     BookingChannel
}

type BookingRepository interface {
	Create(ctx context.Context, b *Booking) error
	FindByID(ctx context.Context, id uuid.UUID) (*Booking, error)
	List(ctx context.Context, q BookingQuery, page shared.Page) (shared.Paged[Booking], error)
	Transition(ctx context.Context, id uuid.UUID, from, to BookingStatus) error
}

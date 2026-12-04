package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ticketing/shared"
)

type EventCategory string

const (
	CategoryConcert    EventCategory = "concert"
	CategoryConference EventCategory = "conference"
	CategoryWorkshop   EventCategory = "workshop"
	CategorySports     EventCategory = "sports"
	CategoryOther      EventCategory = "other"
)

type EventStatus string

const (
	EventDraft     EventStatus = "draft"
	EventPublished EventStatus = "published"
	EventCancelled EventStatus = "cancelled"
)

type Event struct {
	ID          uuid.UUID
	OrganizerID uuid.UUID
	Title       string
	Description string
	Category    EventCategory
	Venue       string
	StartsAt    time.Time
	EndsAt      time.Time
	ImageURL    string
	Status      EventStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (e *Event) Publish() error {
	if e.Status != EventDraft {
		return shared.Conflict("only draft events can be published")
	}
	e.Status = EventPublished
	return nil
}

func (e *Event) Cancel() error {
	if e.Status == EventCancelled {
		return shared.Conflict("event is already cancelled")
	}
	e.Status = EventCancelled
	return nil
}

func (e *Event) ManagedBy(p Principal) bool {
	return p.Role == RoleAdmin || e.OrganizerID == p.UserID
}

func (e *Event) VisibleTo(p Principal) bool {
	return e.Status == EventPublished || e.ManagedBy(p)
}

func (e *Event) ValidateSchedule() error {
	if !e.EndsAt.After(e.StartsAt) {
		return shared.Invalid("ends_at must be after starts_at")
	}
	return nil
}

type EventQuery struct {
	OrganizerID  *uuid.UUID
	Status       EventStatus
	Search       string
	Category     EventCategory
	From         *time.Time
	To           *time.Time
	UpcomingOnly bool
}

type EventRepository interface {
	Create(ctx context.Context, e *Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*Event, error)
	Update(ctx context.Context, e *Event) error
	List(ctx context.Context, q EventQuery, page shared.Page) (shared.Paged[Event], error)
}

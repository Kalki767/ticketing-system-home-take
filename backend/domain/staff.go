package domain

import (
	"context"

	"github.com/google/uuid"

	"ticketing/shared"
)

type StaffAccount struct {
	User        User
	OrganizerID uuid.UUID
	EventIDs    []uuid.UUID
}

type StaffRepository interface {
	Create(ctx context.Context, organizerID, userID uuid.UUID) error
	Find(ctx context.Context, userID uuid.UUID) (*StaffAccount, error)
	List(ctx context.Context, organizerID uuid.UUID, role Role, page shared.Page) (shared.Paged[StaffAccount], error)
	// ReplaceAssignments sets the staff member's events among those owned by the organizer.
	ReplaceAssignments(ctx context.Context, staffID, organizerID uuid.UUID, eventIDs []uuid.UUID) error
	IsAssigned(ctx context.Context, userID, eventID uuid.UUID) (bool, error)
	AssignedEvents(ctx context.Context, userID uuid.UUID) ([]Event, error)
}

package domain

import (
	"context"

	"github.com/google/uuid"

	"ticketing/shared"
)

type OrganizerProfile struct {
	UserID           uuid.UUID
	OrganizationName string
	Phone            string
}

type Organizer struct {
	User    User
	Profile OrganizerProfile
}

type OrganizerRepository interface {
	Create(ctx context.Context, p *OrganizerProfile) error
	Find(ctx context.Context, userID uuid.UUID) (*Organizer, error)
	List(ctx context.Context, status UserStatus, page shared.Page) (shared.Paged[Organizer], error)
	UpdateProfile(ctx context.Context, p *OrganizerProfile) error
}

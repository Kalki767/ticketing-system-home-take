package event

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type CreateInput struct {
	Title       string
	Description string
	Category    domain.EventCategory
	Venue       string
	ImageURL    string
	StartsAt    time.Time
	EndsAt      time.Time
}

type UpdateInput struct {
	Title       *string
	Description *string
	Category    *domain.EventCategory
	Venue       *string
	ImageURL    *string
	StartsAt    *time.Time
	EndsAt      *time.Time
}

type Service struct {
	events domain.EventRepository
}

func NewService(events domain.EventRepository) *Service {
	return &Service{events: events}
}

func (s *Service) Create(ctx context.Context, p domain.Principal, in CreateInput) (*domain.Event, error) {
	e := &domain.Event{
		OrganizerID: p.UserID,
		Title:       strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description),
		Category:    in.Category,
		Venue:       strings.TrimSpace(in.Venue),
		ImageURL:    in.ImageURL,
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		Status:      domain.EventDraft,
	}
	if !e.StartsAt.After(time.Now()) {
		return nil, shared.Invalid("starts_at must be in the future")
	}
	if err := e.ValidateSchedule(); err != nil {
		return nil, err
	}
	if err := s.events.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) Get(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Event, error) {
	e, err := s.events.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Status != domain.EventPublished && !canManage(p, e) {
		return nil, shared.NotFound("event not found")
	}
	return e, nil
}

func (s *Service) Update(ctx context.Context, p domain.Principal, id uuid.UUID, in UpdateInput) (*domain.Event, error) {
	e, err := s.loadOwned(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if e.Status == domain.EventCancelled {
		return nil, shared.Conflict("cancelled events cannot be edited")
	}
	apply(e, in)
	if err := e.ValidateSchedule(); err != nil {
		return nil, err
	}
	if err := s.events.Update(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) Publish(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Event, error) {
	e, err := s.loadOwned(ctx, p, id)
	if err != nil {
		return nil, err
	}
	return s.transition(ctx, e, e.Publish)
}

func (s *Service) Cancel(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Event, error) {
	e, err := s.events.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canManage(p, e) {
		return nil, shared.Forbidden("you cannot modify this event")
	}
	return s.transition(ctx, e, e.Cancel)
}

func (s *Service) ListPublished(ctx context.Context, q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
	q.Status = domain.EventPublished
	q.OrganizerID = nil
	q.UpcomingOnly = true
	return s.events.List(ctx, q, page)
}

func (s *Service) ListOwn(ctx context.Context, p domain.Principal, q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
	q.OrganizerID = &p.UserID
	return s.events.List(ctx, q, page)
}

func (s *Service) ListAll(ctx context.Context, q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
	return s.events.List(ctx, q, page)
}

func (s *Service) loadOwned(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Event, error) {
	e, err := s.events.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.OrganizerID != p.UserID {
		return nil, shared.Forbidden("you cannot modify this event")
	}
	return e, nil
}

func (s *Service) transition(ctx context.Context, e *domain.Event, change func() error) (*domain.Event, error) {
	if err := change(); err != nil {
		return nil, err
	}
	if err := s.events.Update(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func canManage(p domain.Principal, e *domain.Event) bool {
	return p.Role == domain.RoleAdmin || e.OrganizerID == p.UserID
}

func apply(e *domain.Event, in UpdateInput) {
	if in.Title != nil {
		e.Title = strings.TrimSpace(*in.Title)
	}
	if in.Description != nil {
		e.Description = strings.TrimSpace(*in.Description)
	}
	if in.Category != nil {
		e.Category = *in.Category
	}
	if in.Venue != nil {
		e.Venue = strings.TrimSpace(*in.Venue)
	}
	if in.ImageURL != nil {
		e.ImageURL = *in.ImageURL
	}
	if in.StartsAt != nil {
		e.StartsAt = *in.StartsAt
	}
	if in.EndsAt != nil {
		e.EndsAt = *in.EndsAt
	}
}

package tickettype

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type CreateInput struct {
	Name           string
	PriceCents     int64
	TotalQuantity  int
	SaleStartsAt   time.Time
	SaleEndsAt     time.Time
	MaxPerPurchase int
}

type UpdateInput struct {
	Name           *string
	PriceCents     *int64
	TotalQuantity  *int
	SaleStartsAt   *time.Time
	SaleEndsAt     *time.Time
	MaxPerPurchase *int
}

type Service struct {
	events domain.EventRepository
	types  domain.TicketTypeRepository
}

func NewService(events domain.EventRepository, types domain.TicketTypeRepository) *Service {
	return &Service{events: events, types: types}
}

func (s *Service) Create(ctx context.Context, p domain.Principal, eventID uuid.UUID, in CreateInput) (*domain.TicketType, error) {
	e, err := s.ownedEvent(ctx, p, eventID)
	if err != nil {
		return nil, err
	}
	t := &domain.TicketType{
		EventID:        eventID,
		Name:           strings.TrimSpace(in.Name),
		PriceCents:     in.PriceCents,
		TotalQuantity:  in.TotalQuantity,
		SaleStartsAt:   in.SaleStartsAt,
		SaleEndsAt:     in.SaleEndsAt,
		MaxPerPurchase: in.MaxPerPurchase,
	}
	if err := validateSaleWindow(t, e); err != nil {
		return nil, err
	}
	if err := s.types.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) Update(ctx context.Context, p domain.Principal, id uuid.UUID, in UpdateInput) (*domain.TicketType, error) {
	t, err := s.types.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	e, err := s.ownedEvent(ctx, p, t.EventID)
	if err != nil {
		return nil, err
	}
	apply(t, in)
	if t.TotalQuantity < t.SoldQuantity {
		return nil, shared.Invalid("total_quantity cannot be lower than tickets already sold")
	}
	if err := validateSaleWindow(t, e); err != nil {
		return nil, err
	}
	if err := s.types.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) List(ctx context.Context, p domain.Principal, eventID uuid.UUID) ([]domain.TicketType, error) {
	e, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if !e.VisibleTo(p) {
		return nil, shared.NotFound("event not found")
	}
	return s.types.ListByEvent(ctx, eventID)
}

func (s *Service) ownedEvent(ctx context.Context, p domain.Principal, eventID uuid.UUID) (*domain.Event, error) {
	e, err := s.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if e.OrganizerID != p.UserID {
		return nil, shared.Forbidden("you cannot modify this event")
	}
	if e.Status == domain.EventCancelled {
		return nil, shared.Conflict("cancelled events cannot be changed")
	}
	return e, nil
}

func validateSaleWindow(t *domain.TicketType, e *domain.Event) error {
	if !t.SaleEndsAt.After(t.SaleStartsAt) {
		return shared.Invalid("sale_ends_at must be after sale_starts_at")
	}
	if t.SaleEndsAt.After(e.EndsAt) {
		return shared.Invalid("sale_ends_at cannot be after the event ends")
	}
	return nil
}

func apply(t *domain.TicketType, in UpdateInput) {
	if in.Name != nil {
		t.Name = strings.TrimSpace(*in.Name)
	}
	if in.PriceCents != nil {
		t.PriceCents = *in.PriceCents
	}
	if in.TotalQuantity != nil {
		t.TotalQuantity = *in.TotalQuantity
	}
	if in.SaleStartsAt != nil {
		t.SaleStartsAt = *in.SaleStartsAt
	}
	if in.SaleEndsAt != nil {
		t.SaleEndsAt = *in.SaleEndsAt
	}
	if in.MaxPerPurchase != nil {
		t.MaxPerPurchase = *in.MaxPerPurchase
	}
}

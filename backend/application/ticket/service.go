package ticket

import (
	"context"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type QRRenderer interface {
	PNG(content string) ([]byte, error)
}

type Service struct {
	tickets domain.TicketRepository
	qr      QRRenderer
}

func NewService(tickets domain.TicketRepository, qr QRRenderer) *Service {
	return &Service{tickets: tickets, qr: qr}
}

func (s *Service) List(ctx context.Context, p domain.Principal, bookingID *uuid.UUID, page shared.Page) (shared.Paged[domain.TicketView], error) {
	q := domain.TicketQuery{BookingID: bookingID}
	switch p.Role {
	case domain.RoleAttendee:
		q.AttendeeID = &p.UserID
	case domain.RolePOS:
		q.SoldBy = &p.UserID
	case domain.RoleOrganizer:
		q.OrganizerID = &p.UserID
	case domain.RoleAdmin:
	default:
		return shared.Paged[domain.TicketView]{}, shared.Forbidden("your role cannot list tickets")
	}
	return s.tickets.List(ctx, q, page)
}

func (s *Service) Get(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.TicketView, error) {
	v, err := s.tickets.FindView(ctx, id)
	if err != nil {
		return nil, err
	}
	if !v.ViewableBy(p) {
		return nil, shared.NotFound("ticket not found")
	}
	return v, nil
}

func (s *Service) QRCode(ctx context.Context, p domain.Principal, id uuid.UUID) ([]byte, error) {
	v, err := s.Get(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if !v.HeldBy(p) {
		return nil, shared.NotFound("ticket not found")
	}
	return s.qr.PNG(v.Code)
}

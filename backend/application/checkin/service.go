package checkin

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type Result struct {
	Ticket      *domain.TicketView
	CheckedInAt time.Time
}

type Service struct {
	tickets  domain.TicketRepository
	events   domain.EventRepository
	staff    domain.StaffRepository
	checkIns domain.CheckInRepository
}

func NewService(tickets domain.TicketRepository, events domain.EventRepository, staff domain.StaffRepository, checkIns domain.CheckInRepository) *Service {
	return &Service{tickets: tickets, events: events, staff: staff, checkIns: checkIns}
}

func (s *Service) Validate(ctx context.Context, p domain.Principal, code string) (*Result, error) {
	ticket, err := s.tickets.FindViewByCode(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return nil, err
	}
	assigned, err := s.staff.IsAssigned(ctx, p.UserID, ticket.EventID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, shared.Forbidden("this ticket is for an event you are not assigned to")
	}
	event, err := s.events.FindByID(ctx, ticket.EventID)
	if err != nil {
		return nil, err
	}
	if event.Status == domain.EventCancelled {
		return nil, shared.Conflict("this event has been cancelled")
	}
	if ticket.Status == domain.TicketCancelled {
		return nil, shared.Conflict("this ticket has been cancelled")
	}

	at, recorded, err := s.checkIns.Record(ctx, ticket.ID, p.UserID)
	if err != nil {
		return nil, err
	}
	if !recorded {
		return nil, s.alreadyUsed(ctx, ticket.ID)
	}
	ticket.Status = domain.TicketUsed
	return &Result{Ticket: ticket, CheckedInAt: at}, nil
}

func (s *Service) List(ctx context.Context, p domain.Principal, eventID *uuid.UUID, page shared.Page) (shared.Paged[domain.CheckIn], error) {
	q := domain.CheckInQuery{EventID: eventID}
	switch p.Role {
	case domain.RoleScanner:
		q.AssignedTo = &p.UserID
	case domain.RoleOrganizer:
		q.OrganizerID = &p.UserID
	case domain.RoleAdmin:
	default:
		return shared.Paged[domain.CheckIn]{}, shared.Forbidden("your role cannot view attendance")
	}
	return s.checkIns.List(ctx, q, page)
}

func (s *Service) alreadyUsed(ctx context.Context, ticketID uuid.UUID) error {
	previous, err := s.checkIns.FindByTicket(ctx, ticketID)
	if err != nil {
		return shared.Conflict("this ticket cannot be used")
	}
	return shared.Conflict(fmt.Sprintf("this ticket was already checked in at %s", previous.CheckedInAt.UTC().Format("15:04 UTC")))
}

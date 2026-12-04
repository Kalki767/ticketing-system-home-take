package booking

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type Line struct {
	TicketTypeID uuid.UUID
	Quantity     int
}

type CreateInput struct {
	EventID uuid.UUID
	Lines   []Line
}

type SaleRecorder interface {
	RecordSale(ctx context.Context, b *domain.Booking) error
}

type Deps struct {
	Events   domain.EventRepository
	Types    domain.TicketTypeRepository
	Bookings domain.BookingRepository
	Payments domain.PaymentRepository
	Tickets  domain.TicketRepository
	Staff    domain.StaffRepository
	Sales    SaleRecorder
	Tx       domain.Transactor
}

type Service struct {
	events   domain.EventRepository
	types    domain.TicketTypeRepository
	bookings domain.BookingRepository
	payments domain.PaymentRepository
	tickets  domain.TicketRepository
	staff    domain.StaffRepository
	sales    SaleRecorder
	tx       domain.Transactor
}

func NewService(d Deps) *Service {
	return &Service{
		events: d.Events, types: d.Types, bookings: d.Bookings, payments: d.Payments,
		tickets: d.Tickets, staff: d.Staff, sales: d.Sales, tx: d.Tx,
	}
}

func (s *Service) Create(ctx context.Context, p domain.Principal, in CreateInput) (*domain.Booking, error) {
	e, err := s.events.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if !e.VisibleTo(p) {
		return nil, shared.NotFound("event not found")
	}
	if err := ensureOnSale(e); err != nil {
		return nil, err
	}

	var created *domain.Booking
	err = s.tx.Run(ctx, func(ctx context.Context) error {
		items, total, err := s.reserve(ctx, e, in.Lines)
		if err != nil {
			return err
		}
		created = &domain.Booking{
			Reference:  shared.NewBookingReference(),
			EventID:    e.ID,
			Channel:    domain.ChannelOnline,
			AttendeeID: &p.UserID,
			Status:     domain.BookingPending,
			TotalCents: total,
			Items:      items,
		}
		return s.bookings.Create(ctx, created)
	})
	if err != nil {
		return nil, err
	}
	return s.bookings.FindByID(ctx, created.ID)
}

func (s *Service) Get(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Booking, error) {
	b, err := s.bookings.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !b.ViewableBy(p) {
		return nil, shared.NotFound("booking not found")
	}
	return b, nil
}

func (s *Service) List(ctx context.Context, p domain.Principal, page shared.Page) (shared.Paged[domain.Booking], error) {
	var q domain.BookingQuery
	switch p.Role {
	case domain.RoleAttendee:
		q.AttendeeID = &p.UserID
	case domain.RolePOS:
		q.SoldBy = &p.UserID
	case domain.RoleOrganizer:
		q.OrganizerID = &p.UserID
	case domain.RoleAdmin:
	default:
		return shared.Paged[domain.Booking]{}, shared.Forbidden("your role cannot list bookings")
	}
	return s.bookings.List(ctx, q, page)
}

func (s *Service) Cancel(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Booking, error) {
	b, err := s.ownedBooking(ctx, p, id)
	if err != nil {
		return nil, err
	}
	err = s.tx.Run(ctx, func(ctx context.Context) error {
		if err := s.bookings.Transition(ctx, b.ID, domain.BookingPending, domain.BookingCancelled); err != nil {
			return err
		}
		if err := s.payments.FailPending(ctx, b.ID); err != nil {
			return err
		}
		return s.release(ctx, b)
	})
	if err != nil {
		return nil, err
	}
	return s.bookings.FindByID(ctx, b.ID)
}

func (s *Service) ownedBooking(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Booking, error) {
	b, err := s.Get(ctx, p, id)
	if err != nil {
		return nil, err
	}
	if !b.OwnedByAttendee(p) {
		return nil, shared.Forbidden("only the purchasing attendee can do this")
	}
	return b, nil
}

// reserve validates every line and takes stock atomically; unit prices come from the reservation itself.
func (s *Service) reserve(ctx context.Context, e *domain.Event, lines []Line) ([]domain.BookingItem, int64, error) {
	if len(lines) == 0 {
		return nil, 0, shared.Invalid("at least one ticket is required")
	}
	// A stable lock order avoids deadlocks between concurrent multi-line bookings.
	ordered := slices.Clone(lines)
	slices.SortFunc(ordered, func(a, b Line) int {
		return strings.Compare(a.TicketTypeID.String(), b.TicketTypeID.String())
	})

	items := make([]domain.BookingItem, 0, len(ordered))
	var total int64
	for i, line := range ordered {
		if i > 0 && line.TicketTypeID == ordered[i-1].TicketTypeID {
			return nil, 0, shared.Invalid("each ticket type may appear only once")
		}
		tt, err := s.sellable(ctx, e, line)
		if err != nil {
			return nil, 0, err
		}
		price, err := s.types.Reserve(ctx, tt.ID, line.Quantity)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, domain.BookingItem{
			TicketTypeID:   tt.ID,
			TicketTypeName: tt.Name,
			Quantity:       line.Quantity,
			UnitPriceCents: price,
		})
		total += price * int64(line.Quantity)
	}
	return items, total, nil
}

func (s *Service) sellable(ctx context.Context, e *domain.Event, line Line) (*domain.TicketType, error) {
	if line.Quantity < 1 {
		return nil, shared.Invalid("quantity must be at least 1")
	}
	tt, err := s.types.FindByID(ctx, line.TicketTypeID)
	if err != nil {
		return nil, err
	}
	if tt.EventID != e.ID {
		return nil, shared.Invalid("ticket type does not belong to this event")
	}
	if now := time.Now(); now.Before(tt.SaleStartsAt) || now.After(tt.SaleEndsAt) {
		return nil, shared.Conflict(fmt.Sprintf("sales for %q are not open", tt.Name))
	}
	if line.Quantity > tt.MaxPerPurchase {
		return nil, shared.Invalid(fmt.Sprintf("at most %d tickets of %q per purchase", tt.MaxPerPurchase, tt.Name))
	}
	return tt, nil
}

func (s *Service) release(ctx context.Context, b *domain.Booking) error {
	for _, item := range b.Items {
		if err := s.types.Release(ctx, item.TicketTypeID, item.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) issueTickets(ctx context.Context, b *domain.Booking) error {
	var tickets []domain.Ticket
	for _, item := range b.Items {
		for range item.Quantity {
			tickets = append(tickets, domain.Ticket{
				Number:       shared.NewTicketNumber(),
				Code:         shared.NewTicketCode(),
				BookingID:    b.ID,
				TicketTypeID: item.TicketTypeID,
				EventID:      b.EventID,
			})
		}
	}
	return s.tickets.CreateMany(ctx, tickets)
}

func ensureOnSale(e *domain.Event) error {
	if e.Status != domain.EventPublished || !e.EndsAt.After(time.Now()) {
		return shared.Conflict("event is not open for ticket sales")
	}
	return nil
}

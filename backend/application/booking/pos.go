package booking

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type POSSaleInput struct {
	EventID      uuid.UUID
	Lines        []Line
	CustomerName string
}

// SellPOS records a cash sale made by an assigned point-of-sale account.
func (s *Service) SellPOS(ctx context.Context, p domain.Principal, in POSSaleInput) (*domain.Booking, error) {
	e, err := s.events.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	assigned, err := s.staff.IsAssigned(ctx, p.UserID, e.ID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, shared.Forbidden("you are not assigned to this event")
	}
	if err := ensureOnSale(e); err != nil {
		return nil, err
	}

	var sale *domain.Booking
	err = s.tx.Run(ctx, func(ctx context.Context) error {
		items, total, err := s.reserve(ctx, e, in.Lines)
		if err != nil {
			return err
		}
		sale = &domain.Booking{
			Reference:    shared.NewBookingReference(),
			EventID:      e.ID,
			OrganizerID:  e.OrganizerID,
			Channel:      domain.ChannelPOS,
			SoldBy:       &p.UserID,
			CustomerName: strings.TrimSpace(in.CustomerName),
			Status:       domain.BookingConfirmed,
			TotalCents:   total,
			Items:        items,
		}
		if err := s.bookings.Create(ctx, sale); err != nil {
			return err
		}
		cash := &domain.Payment{
			BookingID:   sale.ID,
			Method:      domain.MethodCash,
			Status:      domain.PaymentSucceeded,
			AmountCents: total,
		}
		if err := s.payments.Create(ctx, cash); err != nil {
			return err
		}
		if err := s.issueTickets(ctx, sale); err != nil {
			return err
		}
		return s.sales.RecordSale(ctx, sale)
	})
	if err != nil {
		return nil, err
	}
	return s.bookings.FindByID(ctx, sale.ID)
}

func (s *Service) ListPOSSales(ctx context.Context, p domain.Principal, page shared.Page) (shared.Paged[domain.Booking], error) {
	return s.bookings.List(ctx, domain.BookingQuery{SoldBy: &p.UserID, Channel: domain.ChannelPOS}, page)
}

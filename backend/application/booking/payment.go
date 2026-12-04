package booking

import (
	"context"

	"github.com/google/uuid"

	"ticketing/domain"
)

func (s *Service) InitiatePayment(ctx context.Context, p domain.Principal, bookingID uuid.UUID) (*domain.Payment, error) {
	b, err := s.ownedBooking(ctx, p, bookingID)
	if err != nil {
		return nil, err
	}
	if err := b.EnsurePending(); err != nil {
		return nil, err
	}
	payment := &domain.Payment{
		BookingID:   b.ID,
		Method:      domain.MethodOnlineSimulated,
		Status:      domain.PaymentPending,
		AmountCents: b.TotalCents,
	}
	if err := s.payments.Create(ctx, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

// SimulatePayment settles a pending payment exactly once; a failure releases the reserved stock.
func (s *Service) SimulatePayment(ctx context.Context, p domain.Principal, paymentID uuid.UUID, succeed bool) (*domain.Booking, error) {
	payment, err := s.payments.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	b, err := s.ownedBooking(ctx, p, payment.BookingID)
	if err != nil {
		return nil, err
	}

	err = s.tx.Run(ctx, func(ctx context.Context) error {
		if !succeed {
			return s.failPayment(ctx, b, payment)
		}
		return s.confirmPayment(ctx, b, payment)
	})
	if err != nil {
		return nil, err
	}
	return s.bookings.FindByID(ctx, b.ID)
}

func (s *Service) confirmPayment(ctx context.Context, b *domain.Booking, payment *domain.Payment) error {
	if err := s.payments.Settle(ctx, payment.ID, domain.PaymentSucceeded); err != nil {
		return err
	}
	if err := s.bookings.Transition(ctx, b.ID, domain.BookingPending, domain.BookingConfirmed); err != nil {
		return err
	}
	if err := s.issueTickets(ctx, b); err != nil {
		return err
	}
	return s.sales.RecordSale(ctx, b)
}

func (s *Service) failPayment(ctx context.Context, b *domain.Booking, payment *domain.Payment) error {
	if err := s.payments.Settle(ctx, payment.ID, domain.PaymentFailed); err != nil {
		return err
	}
	if err := s.bookings.Transition(ctx, b.ID, domain.BookingPending, domain.BookingCancelled); err != nil {
		return err
	}
	return s.release(ctx, b)
}

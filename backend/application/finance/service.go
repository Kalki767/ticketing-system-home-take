package finance

import (
	"context"

	"ticketing/domain"
	"ticketing/shared"
)

type Service struct {
	ledger   domain.LedgerRepository
	settings domain.SettingsRepository
}

func NewService(ledger domain.LedgerRepository, settings domain.SettingsRepository) *Service {
	return &Service{ledger: ledger, settings: settings}
}

// RecordSale books a confirmed sale and its platform fee to the organizer's ledger.
func (s *Service) RecordSale(ctx context.Context, b *domain.Booking) error {
	basisPoints, err := s.settings.FeeBasisPoints(ctx)
	if err != nil {
		return err
	}
	fee := domain.PlatformFee(b.TotalCents, basisPoints)
	return s.ledger.RecordSale(ctx, b.OrganizerID, b.ID, b.TotalCents, fee)
}

func (s *Service) Summary(ctx context.Context, p domain.Principal) (domain.FinanceSummary, error) {
	if p.Role == domain.RoleAdmin {
		return s.ledger.Summary(ctx, nil)
	}
	return s.ledger.Summary(ctx, &p.UserID)
}

func (s *Service) Transactions(ctx context.Context, p domain.Principal, page shared.Page) (shared.Paged[domain.Transaction], error) {
	return s.ledger.Transactions(ctx, p.UserID, page)
}

func (s *Service) OrganizerBalances(ctx context.Context, page shared.Page) (shared.Paged[domain.OrganizerBalance], error) {
	return s.ledger.OrganizerBalances(ctx, page)
}

func (s *Service) FeeBasisPoints(ctx context.Context) (int, error) {
	return s.settings.FeeBasisPoints(ctx)
}

func (s *Service) SetFeeBasisPoints(ctx context.Context, basisPoints int) error {
	if basisPoints < 0 || basisPoints > 10000 {
		return shared.Invalid("fee_basis_points must be between 0 and 10000")
	}
	return s.settings.SetFeeBasisPoints(ctx, basisPoints)
}

func (s *Service) AllTransactions(ctx context.Context, p domain.Principal) ([]domain.Transaction, error) {
	return shared.All(func(page shared.Page) (shared.Paged[domain.Transaction], error) {
		return s.ledger.Transactions(ctx, p.UserID, page)
	})
}

func (s *Service) AllOrganizerBalances(ctx context.Context) ([]domain.OrganizerBalance, error) {
	return shared.All(func(page shared.Page) (shared.Paged[domain.OrganizerBalance], error) {
		return s.ledger.OrganizerBalances(ctx, page)
	})
}

package dashboard

import (
	"context"

	"ticketing/domain"
)

type Service struct {
	stats  domain.DashboardRepository
	ledger domain.LedgerRepository
}

func NewService(stats domain.DashboardRepository, ledger domain.LedgerRepository) *Service {
	return &Service{stats: stats, ledger: ledger}
}

func (s *Service) Get(ctx context.Context, p domain.Principal) (*domain.Dashboard, error) {
	d := &domain.Dashboard{Role: p.Role}
	var err error
	switch p.Role {
	case domain.RoleAdmin:
		d.Admin, err = s.admin(ctx)
	case domain.RoleOrganizer:
		d.Organizer, err = s.organizer(ctx, p)
	case domain.RoleAttendee:
		var a domain.AttendeeDashboard
		a, err = s.stats.Attendee(ctx, p.UserID)
		d.Attendee = &a
	case domain.RolePOS:
		var pos domain.POSDashboard
		pos, err = s.stats.POS(ctx, p.UserID)
		d.POS = &pos
	case domain.RoleScanner:
		var sc domain.ScannerDashboard
		sc, err = s.stats.Scanner(ctx, p.UserID)
		d.Scanner = &sc
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) organizer(ctx context.Context, p domain.Principal) (*domain.OrganizerDashboard, error) {
	totals, err := s.stats.SalesTotals(ctx, &p.UserID)
	if err != nil {
		return nil, err
	}
	finance, err := s.ledger.Summary(ctx, &p.UserID)
	if err != nil {
		return nil, err
	}
	payouts, err := s.stats.PayoutCounts(ctx, &p.UserID)
	if err != nil {
		return nil, err
	}
	return &domain.OrganizerDashboard{Totals: totals, Finance: finance, Payouts: payouts}, nil
}

func (s *Service) admin(ctx context.Context) (*domain.AdminDashboard, error) {
	organizers, err := s.stats.ActiveOrganizers(ctx)
	if err != nil {
		return nil, err
	}
	totals, err := s.stats.SalesTotals(ctx, nil)
	if err != nil {
		return nil, err
	}
	finance, err := s.ledger.Summary(ctx, nil)
	if err != nil {
		return nil, err
	}
	payouts, err := s.stats.PayoutCounts(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &domain.AdminDashboard{Organizers: organizers, Totals: totals, Finance: finance, Payouts: payouts}, nil
}

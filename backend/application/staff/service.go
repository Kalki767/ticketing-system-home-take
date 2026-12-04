package staff

import (
	"context"

	"github.com/google/uuid"

	"ticketing/application/auth"
	"ticketing/domain"
	"ticketing/shared"
)

type CreateInput struct {
	Account auth.RegisterInput
	Role    domain.Role
}

type Service struct {
	staff    domain.StaffRepository
	events   domain.EventRepository
	accounts *auth.Service
	tx       domain.Transactor
}

func NewService(staff domain.StaffRepository, events domain.EventRepository, accounts *auth.Service, tx domain.Transactor) *Service {
	return &Service{staff: staff, events: events, accounts: accounts, tx: tx}
}

func (s *Service) Create(ctx context.Context, p domain.Principal, in CreateInput) (*domain.StaffAccount, error) {
	if in.Role != domain.RolePOS && in.Role != domain.RoleScanner {
		return nil, shared.Invalid("role must be pos or scanner")
	}
	var created *domain.StaffAccount
	err := s.tx.Run(ctx, func(ctx context.Context) error {
		user, err := s.accounts.CreateUser(ctx, in.Account, in.Role, domain.UserActive)
		if err != nil {
			return err
		}
		if err := s.staff.Create(ctx, p.UserID, user.ID); err != nil {
			return err
		}
		created = &domain.StaffAccount{User: *user, OrganizerID: p.UserID}
		return nil
	})
	return created, err
}

func (s *Service) List(ctx context.Context, p domain.Principal, role domain.Role, page shared.Page) (shared.Paged[domain.StaffAccount], error) {
	return s.staff.List(ctx, p.UserID, role, page)
}

func (s *Service) SetEvents(ctx context.Context, p domain.Principal, staffID uuid.UUID, eventIDs []uuid.UUID) (*domain.StaffAccount, error) {
	account, err := s.staff.Find(ctx, staffID)
	if err != nil {
		return nil, err
	}
	if account.OrganizerID != p.UserID {
		return nil, shared.NotFound("staff account not found")
	}
	unique := make(map[uuid.UUID]struct{}, len(eventIDs))
	for _, id := range eventIDs {
		if _, seen := unique[id]; seen {
			continue
		}
		unique[id] = struct{}{}
		e, err := s.events.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if e.OrganizerID != p.UserID {
			return nil, shared.Forbidden("you can only assign your own events")
		}
	}
	ids := make([]uuid.UUID, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	if err := s.staff.ReplaceAssignments(ctx, staffID, p.UserID, ids); err != nil {
		return nil, err
	}
	return s.staff.Find(ctx, staffID)
}

func (s *Service) AssignedEvents(ctx context.Context, p domain.Principal) ([]domain.Event, error) {
	return s.staff.AssignedEvents(ctx, p.UserID)
}

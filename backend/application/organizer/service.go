package organizer

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"ticketing/application/auth"
	"ticketing/domain"
	"ticketing/shared"
)

type RegisterInput struct {
	Account          auth.RegisterInput
	OrganizationName string
	Phone            string
}

type Service struct {
	organizers domain.OrganizerRepository
	users      domain.UserRepository
	accounts   *auth.Service
	tx         domain.Transactor
}

func NewService(organizers domain.OrganizerRepository, users domain.UserRepository, accounts *auth.Service, tx domain.Transactor) *Service {
	return &Service{organizers: organizers, users: users, accounts: accounts, tx: tx}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*domain.Organizer, error) {
	var created *domain.Organizer
	err := s.tx.Run(ctx, func(ctx context.Context) error {
		user, err := s.accounts.CreateUser(ctx, in.Account, domain.RoleOrganizer, domain.UserPending)
		if err != nil {
			return err
		}
		profile := domain.OrganizerProfile{
			UserID:           user.ID,
			OrganizationName: strings.TrimSpace(in.OrganizationName),
			Phone:            strings.TrimSpace(in.Phone),
		}
		if err := s.organizers.Create(ctx, &profile); err != nil {
			return err
		}
		created = &domain.Organizer{User: *user, Profile: profile}
		return nil
	})
	return created, err
}

func (s *Service) List(ctx context.Context, status domain.UserStatus, page shared.Page) (shared.Paged[domain.Organizer], error) {
	return s.organizers.List(ctx, status, page)
}

func (s *Service) Approve(ctx context.Context, id uuid.UUID) error {
	return s.review(ctx, id, domain.UserActive)
}

func (s *Service) Reject(ctx context.Context, id uuid.UUID) error {
	return s.review(ctx, id, domain.UserRejected)
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*domain.Organizer, error) {
	return s.organizers.Find(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, fullName, organizationName, phone string) (*domain.Organizer, error) {
	err := s.tx.Run(ctx, func(ctx context.Context) error {
		if err := s.users.UpdateName(ctx, userID, strings.TrimSpace(fullName)); err != nil {
			return err
		}
		return s.organizers.UpdateProfile(ctx, &domain.OrganizerProfile{
			UserID:           userID,
			OrganizationName: strings.TrimSpace(organizationName),
			Phone:            strings.TrimSpace(phone),
		})
	})
	if err != nil {
		return nil, err
	}
	return s.organizers.Find(ctx, userID)
}

func (s *Service) review(ctx context.Context, id uuid.UUID, status domain.UserStatus) error {
	org, err := s.organizers.Find(ctx, id)
	if err != nil {
		return err
	}
	if org.User.Status != domain.UserPending {
		return shared.Conflict("organizer is not awaiting review")
	}
	return s.users.UpdateStatus(ctx, id, status)
}

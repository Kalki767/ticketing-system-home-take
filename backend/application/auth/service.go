package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"ticketing/domain"
	"ticketing/shared"
)

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Matches(hash, plain string) bool
}

type TokenIssuer interface {
	Issue(userID uuid.UUID, role domain.Role) (string, error)
}

type Session struct {
	Token string
	User  *domain.User
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

type Service struct {
	users  domain.UserRepository
	hasher PasswordHasher
	tokens TokenIssuer
}

func NewService(users domain.UserRepository, hasher PasswordHasher, tokens TokenIssuer) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens}
}

func (s *Service) RegisterAttendee(ctx context.Context, in RegisterInput) (*Session, error) {
	user, err := s.CreateUser(ctx, in, domain.RoleAttendee, domain.UserActive)
	if err != nil {
		return nil, err
	}
	return s.session(user)
}

func (s *Service) CreateUser(ctx context.Context, in RegisterInput, role domain.Role, status domain.UserStatus) (*domain.User, error) {
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Email:        normalizeEmail(in.Email),
		PasswordHash: hash,
		FullName:     strings.TrimSpace(in.FullName),
		Role:         role,
		Status:       status,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*Session, error) {
	invalid := shared.Unauthorized("invalid email or password")

	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if shared.IsKind(err, shared.KindNotFound) {
		return nil, invalid
	}
	if err != nil {
		return nil, err
	}
	if !s.hasher.Matches(user.PasswordHash, password) {
		return nil, invalid
	}
	switch user.Status {
	case domain.UserPending:
		return nil, shared.Forbidden("account is awaiting administrator approval")
	case domain.UserRejected:
		return nil, shared.Forbidden("account registration was rejected")
	}
	return s.session(user)
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *Service) session(user *domain.User) (*Session, error) {
	token, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &Session{Token: token, User: user}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

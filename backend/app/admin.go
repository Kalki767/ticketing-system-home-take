package app

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/application/auth"
	"ticketing/domain"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

func CreateAdmin(ctx context.Context, pool *pgxpool.Pool, jwtSecret string, in auth.RegisterInput) error {
	service := auth.NewService(
		repository.NewUserRepository(pool),
		security.PasswordHasher{},
		security.NewTokenService(jwtSecret, time.Hour),
	)
	_, err := service.CreateUser(ctx, in, domain.RoleAdmin, domain.UserActive)
	return err
}

package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/application/auth"
	"ticketing/delivery/handler"
	"ticketing/delivery/router"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

const tokenTTL = 24 * time.Hour

func NewRouter(pool *pgxpool.Pool, jwtSecret string) *gin.Engine {
	tokens := security.NewTokenService(jwtSecret, tokenTTL)
	authService := auth.NewService(repository.NewUserRepository(pool), security.PasswordHasher{}, tokens)

	return router.New(router.Deps{
		Verifier: tokens,
		Auth:     handler.NewAuthHandler(authService),
	})
}

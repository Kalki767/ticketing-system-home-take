package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/application/auth"
	"ticketing/application/event"
	"ticketing/application/organizer"
	"ticketing/delivery/handler"
	"ticketing/delivery/router"
	"ticketing/infrastructure/database"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

const tokenTTL = 24 * time.Hour

func NewRouter(pool *pgxpool.Pool, jwtSecret string) *gin.Engine {
	tx := database.NewTxManager(pool)
	tokens := security.NewTokenService(jwtSecret, tokenTTL)

	users := repository.NewUserRepository(pool)
	organizers := repository.NewOrganizerRepository(pool)
	events := repository.NewEventRepository(pool)

	authService := auth.NewService(users, security.PasswordHasher{}, tokens)
	organizerService := organizer.NewService(organizers, users, authService, tx)
	eventService := event.NewService(events)

	return router.New(router.Deps{
		Verifier:  tokens,
		Auth:      handler.NewAuthHandler(authService),
		Organizer: handler.NewOrganizerHandler(organizerService),
		Event:     handler.NewEventHandler(eventService),
	})
}

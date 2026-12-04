package router

import (
	"github.com/gin-gonic/gin"

	"ticketing/delivery/handler"
	"ticketing/delivery/middleware"
	"ticketing/domain"
)

type Deps struct {
	Verifier  middleware.TokenVerifier
	Auth      *handler.AuthHandler
	Organizer *handler.OrganizerHandler
}

func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	api.GET("/health/", handler.Health)
	api.POST("/auth/register/", d.Auth.Register)
	api.POST("/auth/register-organizer/", d.Organizer.Register)
	api.POST("/auth/login/", d.Auth.Login)

	authed := api.Group("", middleware.Authenticate(d.Verifier))
	authed.GET("/auth/me/", d.Auth.Me)

	organizer := authed.Group("/organizer", middleware.RequireRole(domain.RoleOrganizer))
	organizer.GET("/profile/", d.Organizer.Profile)
	organizer.PATCH("/profile/", d.Organizer.UpdateProfile)

	admin := authed.Group("/admin", middleware.RequireRole(domain.RoleAdmin))
	admin.GET("/organizers/", d.Organizer.AdminList)
	admin.POST("/organizers/:id/approve/", d.Organizer.Approve)
	admin.POST("/organizers/:id/reject/", d.Organizer.Reject)

	return r
}

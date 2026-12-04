package router

import (
	"github.com/gin-gonic/gin"

	"ticketing/delivery/handler"
	"ticketing/delivery/middleware"
	"ticketing/domain"
)

type Deps struct {
	Verifier   middleware.TokenVerifier
	Auth       *handler.AuthHandler
	Organizer  *handler.OrganizerHandler
	Event      *handler.EventHandler
	TicketType *handler.TicketTypeHandler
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

	authed.GET("/events/", d.Event.List)
	authed.GET("/events/:id/", d.Event.Get)
	authed.POST("/events/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Create)
	authed.PATCH("/events/:id/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Update)
	authed.POST("/events/:id/publish/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Publish)
	authed.GET("/events/:id/ticket-types/", d.TicketType.List)
	authed.POST("/events/:id/ticket-types/", middleware.RequireRole(domain.RoleOrganizer), d.TicketType.Create)
	authed.PATCH("/ticket-types/:id/", middleware.RequireRole(domain.RoleOrganizer), d.TicketType.Update)
	authed.POST("/events/:id/cancel/", middleware.RequireRole(domain.RoleOrganizer, domain.RoleAdmin), d.Event.Cancel)

	organizer := authed.Group("/organizer", middleware.RequireRole(domain.RoleOrganizer))
	organizer.GET("/profile/", d.Organizer.Profile)
	organizer.PATCH("/profile/", d.Organizer.UpdateProfile)
	organizer.GET("/events/", d.Event.ListOwn)

	admin := authed.Group("/admin", middleware.RequireRole(domain.RoleAdmin))
	admin.GET("/events/", d.Event.ListAll)
	admin.GET("/organizers/", d.Organizer.AdminList)
	admin.POST("/organizers/:id/approve/", d.Organizer.Approve)
	admin.POST("/organizers/:id/reject/", d.Organizer.Reject)

	return r
}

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
	Booking    *handler.BookingHandler
	Ticket     *handler.TicketHandler
	Staff      *handler.StaffHandler
	POS        *handler.POSHandler
	CheckIn    *handler.CheckInHandler
	Finance    *handler.FinanceHandler
	Payout     *handler.PayoutHandler
	Dashboard  *handler.DashboardHandler
}

func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	api.GET("/health/", handler.Health)
	api.GET("/docs/", handler.SwaggerUI)
	api.GET("/docs/openapi.yaml", handler.OpenAPISpec)
	api.POST("/auth/register/", d.Auth.Register)
	api.POST("/auth/register-organizer/", d.Organizer.Register)
	api.POST("/auth/login/", d.Auth.Login)

	authed := api.Group("", middleware.Authenticate(d.Verifier))
	authed.GET("/auth/me/", d.Auth.Me)
	authed.GET("/dashboard/", d.Dashboard.Get)

	authed.GET("/events/", d.Event.List)
	authed.GET("/events/:id/", d.Event.Get)
	authed.POST("/events/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Create)
	authed.PATCH("/events/:id/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Update)
	authed.POST("/events/:id/publish/", middleware.RequireRole(domain.RoleOrganizer), d.Event.Publish)
	authed.GET("/events/:id/ticket-types/", d.TicketType.List)
	authed.POST("/events/:id/ticket-types/", middleware.RequireRole(domain.RoleOrganizer), d.TicketType.Create)
	authed.PATCH("/ticket-types/:id/", middleware.RequireRole(domain.RoleOrganizer), d.TicketType.Update)
	authed.POST("/events/:id/cancel/", middleware.RequireRole(domain.RoleOrganizer, domain.RoleAdmin), d.Event.Cancel)

	attendee := middleware.RequireRole(domain.RoleAttendee)
	authed.POST("/bookings/", attendee, d.Booking.Create)
	authed.GET("/bookings/", d.Booking.List)
	authed.GET("/bookings/:id/", d.Booking.Get)
	authed.POST("/bookings/:id/cancel/", attendee, d.Booking.Cancel)
	authed.POST("/bookings/:id/payments/", attendee, d.Booking.InitiatePayment)
	authed.POST("/payments/:id/simulate/", attendee, d.Booking.SimulatePayment)

	authed.GET("/tickets/", d.Ticket.List)
	authed.POST("/tickets/validate/", middleware.RequireRole(domain.RoleScanner), d.CheckIn.Validate)
	authed.GET("/tickets/:id/", d.Ticket.Get)
	authed.GET("/tickets/:id/qr/", d.Ticket.QRCode)

	authed.GET("/staff/events/", middleware.RequireRole(domain.RolePOS, domain.RoleScanner), d.Staff.AssignedEvents)

	authed.GET("/check-ins/", middleware.RequireRole(domain.RoleScanner, domain.RoleOrganizer, domain.RoleAdmin), d.CheckIn.List)

	pos := authed.Group("/pos", middleware.RequireRole(domain.RolePOS))
	pos.POST("/sales/", d.POS.Sell)
	pos.GET("/sales/", d.POS.List)

	organizer := authed.Group("/organizer", middleware.RequireRole(domain.RoleOrganizer))
	organizer.GET("/profile/", d.Organizer.Profile)
	organizer.PATCH("/profile/", d.Organizer.UpdateProfile)
	organizer.GET("/events/", d.Event.ListOwn)
	organizer.GET("/balance/", d.Finance.Balance)
	organizer.GET("/transactions/", d.Finance.Transactions)
	organizer.GET("/payout-accounts/", d.Payout.ListAccounts)
	organizer.POST("/payout-accounts/", d.Payout.CreateAccount)
	organizer.GET("/payouts/", d.Payout.ListOwn)
	organizer.POST("/payouts/", d.Payout.Request)
	organizer.POST("/staff/", d.Staff.Create)
	organizer.GET("/staff/", d.Staff.List)
	organizer.PUT("/staff/:id/events/", d.Staff.SetEvents)

	admin := authed.Group("/admin", middleware.RequireRole(domain.RoleAdmin))
	admin.GET("/events/", d.Event.ListAll)
	admin.GET("/balances/", d.Finance.OrganizerBalances)
	admin.GET("/settings/", d.Finance.GetSettings)
	admin.PUT("/settings/", d.Finance.UpdateSettings)
	admin.GET("/payouts/", d.Payout.ListAll)
	admin.POST("/payouts/:id/approve/", d.Payout.Approve)
	admin.POST("/payouts/:id/reject/", d.Payout.Reject)
	admin.GET("/organizers/", d.Organizer.AdminList)
	admin.POST("/organizers/:id/approve/", d.Organizer.Approve)
	admin.POST("/organizers/:id/reject/", d.Organizer.Reject)

	return r
}

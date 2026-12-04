package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketing/application/auth"
	"ticketing/application/booking"
	"ticketing/application/checkin"
	"ticketing/application/dashboard"
	"ticketing/application/event"
	"ticketing/application/finance"
	"ticketing/application/organizer"
	"ticketing/application/payout"
	"ticketing/application/staff"
	"ticketing/application/ticket"
	"ticketing/application/tickettype"
	"ticketing/delivery/handler"
	"ticketing/delivery/middleware"
	"ticketing/delivery/router"
	"ticketing/infrastructure/database"
	"ticketing/infrastructure/qrcode"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

const (
	tokenTTL     = 24 * time.Hour
	generalLimit = 300
	authLimit    = 10
)

type Options struct {
	RateLimit bool
}

func NewRouter(pool *pgxpool.Pool, jwtSecret string, opts Options) *gin.Engine {
	tx := database.NewTxManager(pool)
	tokens := security.NewTokenService(jwtSecret, tokenTTL)

	users := repository.NewUserRepository(pool)
	organizers := repository.NewOrganizerRepository(pool)
	events := repository.NewEventRepository(pool)
	ticketTypes := repository.NewTicketTypeRepository(pool)
	bookings := repository.NewBookingRepository(pool)
	payments := repository.NewPaymentRepository(pool)
	tickets := repository.NewTicketRepository(pool)
	staffAccounts := repository.NewStaffRepository(pool)
	ledger := repository.NewLedgerRepository(pool)
	settings := repository.NewSettingsRepository(pool)
	payouts := repository.NewPayoutRepository(pool)
	dashboardStats := repository.NewDashboardRepository(pool)
	checkIns := repository.NewCheckInRepository(pool)

	authService := auth.NewService(users, security.PasswordHasher{}, tokens)
	organizerService := organizer.NewService(organizers, users, authService, tx)
	eventService := event.NewService(events)
	ticketTypeService := tickettype.NewService(events, ticketTypes)
	staffService := staff.NewService(staffAccounts, events, authService, tx)
	checkInService := checkin.NewService(tickets, events, staffAccounts, checkIns)
	ticketService := ticket.NewService(tickets, qrcode.Renderer{})
	financeService := finance.NewService(ledger, settings)
	payoutService := payout.NewService(payouts, ledger, tx)
	dashboardService := dashboard.NewService(dashboardStats, ledger)
	bookingService := booking.NewService(booking.Deps{
		Events: events, Types: ticketTypes, Bookings: bookings, Payments: payments,
		Tickets: tickets, Staff: staffAccounts, Sales: financeService, Tx: tx,
	})

	deps := router.Deps{
		Verifier:   tokens,
		Auth:       handler.NewAuthHandler(authService),
		Organizer:  handler.NewOrganizerHandler(organizerService),
		Event:      handler.NewEventHandler(eventService),
		TicketType: handler.NewTicketTypeHandler(ticketTypeService),
		Booking:    handler.NewBookingHandler(bookingService),
		Ticket:     handler.NewTicketHandler(ticketService),
		Staff:      handler.NewStaffHandler(staffService),
		POS:        handler.NewPOSHandler(bookingService),
		CheckIn:    handler.NewCheckInHandler(checkInService),
		Finance:    handler.NewFinanceHandler(financeService),
		Payout:     handler.NewPayoutHandler(payoutService),
		Dashboard:  handler.NewDashboardHandler(dashboardService),
	}
	if opts.RateLimit {
		deps.GeneralLimit = middleware.RateLimit(generalLimit, time.Minute)
		deps.AuthLimit = middleware.RateLimit(authLimit, time.Minute)
	}
	return router.New(deps)
}

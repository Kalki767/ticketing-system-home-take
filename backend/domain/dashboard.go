package domain

import (
	"context"

	"github.com/google/uuid"
)

type SalesTotals struct {
	Events      int
	TicketsSold int
}

type PayoutCounts struct {
	Pending  int
	Approved int
	Rejected int
}

type OrganizerDashboard struct {
	Totals  SalesTotals
	Finance FinanceSummary
	Payouts PayoutCounts
}

type AdminDashboard struct {
	Organizers int
	Totals     SalesTotals
	Finance    FinanceSummary
	Payouts    PayoutCounts
}

type AttendeeDashboard struct {
	Bookings int
	Tickets  int
}

type POSDashboard struct {
	Sales       int
	TicketsSold int
	CashCents   int64
}

type ScannerDashboard struct {
	AssignedEvents int
	CheckIns       int
}

// Dashboard holds only the section that matches the viewer's role.
type Dashboard struct {
	Role      Role
	Organizer *OrganizerDashboard
	Admin     *AdminDashboard
	Attendee  *AttendeeDashboard
	POS       *POSDashboard
	Scanner   *ScannerDashboard
}

type DashboardRepository interface {
	// SalesTotals counts events and issued tickets for one organizer, or platform-wide when nil.
	SalesTotals(ctx context.Context, organizerID *uuid.UUID) (SalesTotals, error)
	PayoutCounts(ctx context.Context, organizerID *uuid.UUID) (PayoutCounts, error)
	ActiveOrganizers(ctx context.Context) (int, error)
	Attendee(ctx context.Context, userID uuid.UUID) (AttendeeDashboard, error)
	POS(ctx context.Context, userID uuid.UUID) (POSDashboard, error)
	Scanner(ctx context.Context, userID uuid.UUID) (ScannerDashboard, error)
}

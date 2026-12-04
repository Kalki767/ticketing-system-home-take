package tests

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type financeBody struct {
	Gross   int64 `json:"gross_cents"`
	Online  int64 `json:"online_sales_cents"`
	POS     int64 `json:"pos_sales_cents"`
	Fee     int64 `json:"platform_fee_cents"`
	Net     int64 `json:"net_cents"`
	PaidOut int64 `json:"paid_out_cents"`
	Pending int64 `json:"pending_payout_cents"`
	Avail   int64 `json:"available_cents"`
}

type payoutCountsBody struct {
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
}

type dashboardBody struct {
	Role      string `json:"role"`
	Organizer *struct {
		TotalEvents int              `json:"total_events"`
		TicketsSold int              `json:"tickets_sold"`
		Finance     financeBody      `json:"finance"`
		Payouts     payoutCountsBody `json:"payouts"`
	} `json:"organizer"`
	Admin *struct {
		TotalOrganizers int              `json:"total_organizers"`
		TotalEvents     int              `json:"total_events"`
		TicketsSold     int              `json:"tickets_sold"`
		Finance         financeBody      `json:"finance"`
		Payouts         payoutCountsBody `json:"payouts"`
	} `json:"admin"`
	Attendee *struct{ Bookings, Tickets int } `json:"attendee"`
	POS      *struct {
		Sales       int   `json:"sales"`
		TicketsSold int   `json:"tickets_sold"`
		CashCents   int64 `json:"cash_cents"`
	} `json:"pos"`
	Scanner *struct {
		AssignedEvents int `json:"assigned_events"`
		CheckIns       int `json:"check_ins"`
	} `json:"scanner"`
}

func dashboardFor(t *testing.T, app *testutil.App, token string) dashboardBody {
	t.Helper()
	res := app.Request(t, http.MethodGet, "/api/dashboard/", token, nil)
	require.Equal(t, http.StatusOK, res.Status)
	var d dashboardBody
	res.Decode(&d)
	return d
}

func TestOrganizerDashboardShowsOnlyOwnFigures(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	s := newSale(t, app, 10000, 20)
	createEvent(t, app, s.organizer.Token, eventPayload("Draft", 48*time.Hour))
	pos := assignedPOS(t, app, s, "pos@example.com")
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)
	posSell(t, app, pos, s, 3)
	accountID := newPayoutAccount(t, app, s.organizer.Token)
	approved := mustRequestPayout(t, app, s.organizer.Token, accountID, 2000)
	rejected := mustRequestPayout(t, app, s.organizer.Token, accountID, 500)
	mustRequestPayout(t, app, s.organizer.Token, accountID, 1000)
	review(t, app, admin.Token, approved.ID, "approve")
	review(t, app, admin.Token, rejected.ID, "reject")
	rival := newSale(t, app, 5000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, rival, 4)

	d := dashboardFor(t, app, s.organizer.Token)

	require.NotNil(t, d.Organizer)
	assert.Equal(t, "organizer", d.Role)
	assert.Equal(t, 2, d.Organizer.TotalEvents)
	assert.Equal(t, 5, d.Organizer.TicketsSold)
	assert.Equal(t, financeBody{
		Gross: 50000, Online: 20000, POS: 30000, Fee: 2500, Net: 47500, PaidOut: 2000, Pending: 1000, Avail: 44500,
	}, d.Organizer.Finance)
	assert.Equal(t, payoutCountsBody{Pending: 1, Approved: 1, Rejected: 1}, d.Organizer.Payouts)
	assert.Nil(t, d.Admin)
}

func TestAdminDashboardAggregatesThePlatform(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	first := newSale(t, app, 10000, 20)
	second := newSale(t, app, 5000, 10)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, first, 2)
	paidBooking(t, app, app.Account(t, domain.RoleAttendee).Token, second, 4)
	mustRequestPayout(t, app, first.organizer.Token, newPayoutAccount(t, app, first.organizer.Token), 1000)

	d := dashboardFor(t, app, admin.Token)

	require.NotNil(t, d.Admin)
	assert.Equal(t, 2, d.Admin.TotalOrganizers)
	assert.Equal(t, 2, d.Admin.TotalEvents)
	assert.Equal(t, 6, d.Admin.TicketsSold)
	assert.Equal(t, int64(40000), d.Admin.Finance.Gross)
	assert.Equal(t, int64(40000), d.Admin.Finance.Online)
	assert.Equal(t, int64(2000), d.Admin.Finance.Fee)
	assert.Equal(t, 1, d.Admin.Payouts.Pending)
	assert.Nil(t, d.Organizer)
}

func TestOtherRoleDashboards(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 20)
	attendee := app.Account(t, domain.RoleAttendee)
	paidBooking(t, app, attendee.Token, s, 2)
	pos := assignedPOS(t, app, s, "pos@example.com")
	posSell(t, app, pos, s, 3)
	scanner := assignedScanner(t, app, s, "scanner@example.com")
	scan(t, app, scanner, listTickets(t, app, attendee.Token, "").Items[0].Code)

	a := dashboardFor(t, app, attendee.Token)
	p := dashboardFor(t, app, pos)
	sc := dashboardFor(t, app, scanner)

	require.NotNil(t, a.Attendee)
	assert.Equal(t, 1, a.Attendee.Bookings)
	assert.Equal(t, 2, a.Attendee.Tickets)
	require.NotNil(t, p.POS)
	assert.Equal(t, 1, p.POS.Sales)
	assert.Equal(t, 3, p.POS.TicketsSold)
	assert.Equal(t, int64(3000), p.POS.CashCents)
	require.NotNil(t, sc.Scanner)
	assert.Equal(t, 1, sc.Scanner.AssignedEvents)
	assert.Equal(t, 1, sc.Scanner.CheckIns)
}

func TestDashboardRequiresAuthentication(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/api/dashboard/", "", nil).Status)
}

package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

func assignedPOS(t *testing.T, app *testutil.App, s sale, email string) string {
	t.Helper()
	staff := createStaff(t, app, s.organizer.Token, email, "pos")
	require.Equal(t, http.StatusOK, assignEvents(t, app, s.organizer.Token, staff.ID, s.event.ID).Status)
	return staffToken(t, app, email)
}

func posSell(t *testing.T, app *testutil.App, token string, s sale, quantity int) *testutil.Result {
	t.Helper()
	payload := s.bookingPayload(quantity)
	payload["customer_name"] = "Walk-in Customer"
	return app.Request(t, http.MethodPost, "/api/pos/sales/", token, payload)
}

func paymentMethod(t *testing.T, bookingID string) string {
	t.Helper()
	var method string
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT method FROM payments WHERE booking_id = $1`, bookingID).Scan(&method))
	return method
}

func TestAssignedPOSRecordsCashSaleAndIssuesTickets(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1500, 10)
	token := assignedPOS(t, app, s, "pos@example.com")

	res := posSell(t, app, token, s, 3)

	require.Equal(t, http.StatusCreated, res.Status)
	var b bookingBody
	res.Decode(&b)
	assert.Equal(t, "pos", b.Channel)
	assert.Equal(t, "confirmed", b.Status)
	assert.Equal(t, int64(4500), b.TotalCents)
	require.NotNil(t, b.Payment)
	assert.Equal(t, "succeeded", b.Payment.Status)
	assert.Equal(t, "cash", paymentMethod(t, b.ID))
	assert.Equal(t, 3, soldQuantity(t, s.ticket.ID))

	tickets := listTickets(t, app, token, "booking_id="+b.ID)
	require.Len(t, tickets.Items, 3)
	assert.Len(t, tickets.Items[0].Code, 20)
}

func TestOnlineAndPOSSalesAreRecordedWithDifferentChannelsAndMethods(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	token := assignedPOS(t, app, s, "pos@example.com")
	attendee := app.Account(t, domain.RoleAttendee)
	online := paidBooking(t, app, attendee.Token, s, 1)
	var cash bookingBody
	posSell(t, app, token, s, 1).Decode(&cash)

	assert.Equal(t, "online_simulated", paymentMethod(t, online.ID))
	assert.Equal(t, "cash", paymentMethod(t, cash.ID))
	var soldBy *string
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT sold_by::text FROM bookings WHERE id = $1`, cash.ID).Scan(&soldBy))
	require.NotNil(t, soldBy)
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT sold_by::text FROM bookings WHERE id = $1`, online.ID).Scan(&soldBy))
	assert.Nil(t, soldBy)
}

func TestPOSCanOnlySellForAssignedEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	other := newSale(t, app, 1000, 10)
	createStaff(t, app, s.organizer.Token, "free@example.com", "pos")
	assigned := assignedPOS(t, app, other, "elsewhere@example.com")

	assert.Equal(t, http.StatusForbidden, posSell(t, app, staffToken(t, app, "free@example.com"), s, 1).Status)
	assert.Equal(t, http.StatusForbidden, posSell(t, app, assigned, s, 1).Status)
	assert.Equal(t, 0, soldQuantity(t, s.ticket.ID))
}

func TestOnlyPOSAccountsCanSellAtThePointOfSale(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)

	assert.Equal(t, http.StatusUnauthorized, posSell(t, app, "", s, 1).Status)
	for _, role := range []domain.Role{domain.RoleAttendee, domain.RoleOrganizer, domain.RoleScanner, domain.RoleAdmin} {
		assert.Equal(t, http.StatusForbidden, posSell(t, app, app.Account(t, role).Token, s, 1).Status, role)
	}
}

func TestPOSSalesShareInventoryWithOnlineSales(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 3)
	token := assignedPOS(t, app, s, "pos@example.com")
	mustBook(t, app, app.Account(t, domain.RoleAttendee).Token, s, 2)

	assert.Equal(t, http.StatusConflict, posSell(t, app, token, s, 2).Status)
	assert.Equal(t, http.StatusCreated, posSell(t, app, token, s, 1).Status)
	assert.Equal(t, http.StatusConflict, posSell(t, app, token, s, 1).Status)
	assert.Equal(t, 3, soldQuantity(t, s.ticket.ID))
}

func TestPOSCannotSellForCancelledEvent(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	token := assignedPOS(t, app, s, "pos@example.com")
	app.Request(t, http.MethodPost, "/api/events/"+s.event.ID+"/cancel/", s.organizer.Token, nil)

	assert.Equal(t, http.StatusConflict, posSell(t, app, token, s, 1).Status)
}

func TestPOSSeesOnlyOwnSales(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	first := assignedPOS(t, app, s, "one@example.com")
	second := assignedPOS(t, app, s, "two@example.com")
	posSell(t, app, first, s, 1)
	posSell(t, app, first, s, 1)
	posSell(t, app, second, s, 1)

	total := func(token string) int {
		res := app.Request(t, http.MethodGet, "/api/pos/sales/", token, nil)
		require.Equal(t, http.StatusOK, res.Status)
		var page struct{ Total int }
		res.Decode(&page)
		return page.Total
	}

	assert.Equal(t, 2, total(first))
	assert.Equal(t, 1, total(second))
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/pos/sales/", s.organizer.Token, nil).Status)
}

func TestPOSCannotReadAnotherPOSSaleOrOrganizerBookings(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	first := assignedPOS(t, app, s, "one@example.com")
	second := assignedPOS(t, app, s, "two@example.com")
	var sold bookingBody
	posSell(t, app, first, s, 1).Decode(&sold)

	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, "/api/bookings/"+sold.ID+"/", second, nil).Status)
	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, "/api/bookings/"+sold.ID+"/", first, nil).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/organizer/profile/", first, nil).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, "/api/organizer/staff/", first, map[string]string{}).Status)
}

package tests

import (
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type bookingBody struct {
	ID         string `json:"id"`
	Reference  string `json:"reference"`
	Status     string `json:"status"`
	Channel    string `json:"channel"`
	TotalCents int64  `json:"total_cents"`
	Items      []struct {
		Quantity       int   `json:"quantity"`
		UnitPriceCents int64 `json:"unit_price_cents"`
		SubtotalCents  int64 `json:"subtotal_cents"`
	} `json:"items"`
	Payment *struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"payment"`
}

type sale struct {
	organizer testutil.Account
	event     eventBody
	ticket    ticketTypeBody
}

func newSale(t *testing.T, app *testutil.App, priceCents int64, quantity int) sale {
	t.Helper()
	organizer := app.Account(t, domain.RoleOrganizer)
	event := publishedEvent(t, app, organizer.Token, "Summer Fest")
	ticket := createTicketType(t, app, organizer.Token, event.ID, ticketTypePayload("Regular", priceCents, quantity))
	return sale{organizer: organizer, event: event, ticket: ticket}
}

func (s sale) bookingPayload(quantity int) map[string]any {
	return map[string]any{
		"event_id": s.event.ID,
		"items":    []map[string]any{{"ticket_type_id": s.ticket.ID, "quantity": quantity}},
	}
}

func book(t *testing.T, app *testutil.App, token string, payload map[string]any) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/bookings/", token, payload)
}

func mustBook(t *testing.T, app *testutil.App, token string, s sale, quantity int) bookingBody {
	t.Helper()
	res := book(t, app, token, s.bookingPayload(quantity))
	require.Equal(t, http.StatusCreated, res.Status)
	var b bookingBody
	res.Decode(&b)
	return b
}

func initiatePayment(t *testing.T, app *testutil.App, token, bookingID string) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/bookings/"+bookingID+"/payments/", token, nil)
}

func simulate(t *testing.T, app *testutil.App, token, paymentID, result string) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/payments/"+paymentID+"/simulate/", token, map[string]string{"result": result})
}

func startPayment(t *testing.T, app *testutil.App, token, bookingID string) string {
	t.Helper()
	res := initiatePayment(t, app, token, bookingID)
	require.Equal(t, http.StatusCreated, res.Status)
	var p struct {
		ID string `json:"id"`
	}
	res.Decode(&p)
	return p.ID
}

func soldQuantity(t *testing.T, ticketTypeID string) int {
	t.Helper()
	var sold int
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT sold_quantity FROM ticket_types WHERE id = $1`, ticketTypeID).Scan(&sold))
	return sold
}

func ticketCount(t *testing.T, bookingID string) int {
	t.Helper()
	var n int
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT count(*) FROM tickets WHERE booking_id = $1`, bookingID).Scan(&n))
	return n
}

func TestBookingTotalIsCalculatedByBackendFromStoredPrice(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 2550, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	payload := s.bookingPayload(3)
	payload["total_cents"] = 1
	payload["items"].([]map[string]any)[0]["unit_price_cents"] = 1

	res := book(t, app, attendee.Token, payload)

	require.Equal(t, http.StatusCreated, res.Status)
	var b bookingBody
	res.Decode(&b)
	assert.Equal(t, int64(7650), b.TotalCents)
	assert.Equal(t, "pending", b.Status)
	assert.Equal(t, "online", b.Channel)
	assert.NotEmpty(t, b.Reference)
	require.Len(t, b.Items, 1)
	assert.Equal(t, int64(2550), b.Items[0].UnitPriceCents)
	assert.Equal(t, int64(7650), b.Items[0].SubtotalCents)
	assert.Equal(t, 3, soldQuantity(t, s.ticket.ID))
}

func TestBookingHonoursPriceChangesAfterwardsAsSnapshot(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 2)

	app.Request(t, http.MethodPatch, "/api/ticket-types/"+s.ticket.ID+"/", s.organizer.Token, map[string]any{"price_cents": 9999})
	res := app.Request(t, http.MethodGet, "/api/bookings/"+b.ID+"/", attendee.Token, nil)

	var after bookingBody
	res.Decode(&after)
	assert.Equal(t, int64(2000), after.TotalCents)
}

func TestBookingRejectsInvalidPurchases(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 3)
	other := newSale(t, app, 1000, 3)
	attendee := app.Account(t, domain.RoleAttendee)

	foreignTicket := s.bookingPayload(1)
	foreignTicket["items"].([]map[string]any)[0]["ticket_type_id"] = other.ticket.ID
	duplicateLines := s.bookingPayload(1)
	duplicateLines["items"] = append(duplicateLines["items"].([]map[string]any), duplicateLines["items"].([]map[string]any)[0])

	cases := map[string]struct {
		payload map[string]any
		status  int
	}{
		"more than max per purchase": {s.bookingPayload(5), http.StatusBadRequest},
		"zero quantity":              {s.bookingPayload(0), http.StatusBadRequest},
		"negative quantity":          {s.bookingPayload(-2), http.StatusBadRequest},
		"no items":                   {map[string]any{"event_id": s.event.ID, "items": []any{}}, http.StatusBadRequest},
		"ticket type of other event": {foreignTicket, http.StatusBadRequest},
		"duplicate lines":            {duplicateLines, http.StatusBadRequest},
		"unknown event":              {map[string]any{"event_id": "2f9b3a51-0000-4000-8000-000000000000", "items": s.bookingPayload(1)["items"]}, http.StatusNotFound},
	}
	for name, c := range cases {
		assert.Equal(t, c.status, book(t, app, attendee.Token, c.payload).Status, name)
	}
	assert.Equal(t, 0, soldQuantity(t, s.ticket.ID))
}

func TestBookingCannotExceedAvailableInventory(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 3)
	first := app.Account(t, domain.RoleAttendee)
	second := app.Account(t, domain.RoleAttendee)
	mustBook(t, app, first.Token, s, 2)

	res := book(t, app, second.Token, s.bookingPayload(2))

	assert.Equal(t, http.StatusConflict, res.Status)
	assert.Equal(t, 2, soldQuantity(t, s.ticket.ID))
	assert.Equal(t, http.StatusCreated, book(t, app, second.Token, s.bookingPayload(1)).Status)
}

func TestBookingRespectsSaleWindowAndEventState(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)

	_, err := testPool.Exec(t.Context(), `UPDATE ticket_types SET sale_ends_at = $2 WHERE id = $1`, s.ticket.ID, time.Now().Add(-time.Minute))
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, book(t, app, attendee.Token, s.bookingPayload(1)).Status)

	_, err = testPool.Exec(t.Context(), `UPDATE ticket_types SET sale_ends_at = now() + interval '1 hour' WHERE id = $1`, s.ticket.ID)
	require.NoError(t, err)
	app.Request(t, http.MethodPost, "/api/events/"+s.event.ID+"/cancel/", s.organizer.Token, nil)
	assert.Equal(t, http.StatusConflict, book(t, app, attendee.Token, s.bookingPayload(1)).Status)
}

func TestOnlyAttendeesCanBook(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)

	assert.Equal(t, http.StatusUnauthorized, book(t, app, "", s.bookingPayload(1)).Status)
	for _, role := range []domain.Role{domain.RoleOrganizer, domain.RoleAdmin, domain.RolePOS, domain.RoleScanner} {
		assert.Equal(t, http.StatusForbidden, book(t, app, app.Account(t, role).Token, s.bookingPayload(1)).Status, role)
	}
}

func TestSuccessfulPaymentConfirmsBookingAndIssuesTickets(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 3)
	paymentID := startPayment(t, app, attendee.Token, b.ID)

	res := simulate(t, app, attendee.Token, paymentID, "success")

	require.Equal(t, http.StatusOK, res.Status)
	var confirmed bookingBody
	res.Decode(&confirmed)
	assert.Equal(t, "confirmed", confirmed.Status)
	require.NotNil(t, confirmed.Payment)
	assert.Equal(t, "succeeded", confirmed.Payment.Status)
	assert.Equal(t, 3, ticketCount(t, b.ID))
	assert.Equal(t, 3, soldQuantity(t, s.ticket.ID))
}

func TestFailedPaymentCancelsBookingAndReleasesStock(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 3)
	paymentID := startPayment(t, app, attendee.Token, b.ID)

	res := simulate(t, app, attendee.Token, paymentID, "failure")

	require.Equal(t, http.StatusOK, res.Status)
	var cancelled bookingBody
	res.Decode(&cancelled)
	assert.Equal(t, "cancelled", cancelled.Status)
	assert.Equal(t, "failed", cancelled.Payment.Status)
	assert.Equal(t, 0, ticketCount(t, b.ID))
	assert.Equal(t, 0, soldQuantity(t, s.ticket.ID))
}

func TestPaymentCannotBeProcessedTwice(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 2)
	paymentID := startPayment(t, app, attendee.Token, b.ID)
	require.Equal(t, http.StatusOK, simulate(t, app, attendee.Token, paymentID, "success").Status)

	assert.Equal(t, http.StatusConflict, simulate(t, app, attendee.Token, paymentID, "success").Status)
	assert.Equal(t, http.StatusConflict, simulate(t, app, attendee.Token, paymentID, "failure").Status)
	assert.Equal(t, http.StatusConflict, initiatePayment(t, app, attendee.Token, b.ID).Status)
	assert.Equal(t, 2, ticketCount(t, b.ID))
	assert.Equal(t, 2, soldQuantity(t, s.ticket.ID))
}

func TestOnlyOneActivePaymentPerBooking(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 1)
	startPayment(t, app, attendee.Token, b.ID)

	assert.Equal(t, http.StatusConflict, initiatePayment(t, app, attendee.Token, b.ID).Status)
}

func TestConcurrentSettlementIssuesTicketsOnce(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 3)
	paymentID := startPayment(t, app, attendee.Token, b.ID)

	var wg sync.WaitGroup
	var succeeded atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if simulate(t, app, attendee.Token, paymentID, "success").Status == http.StatusOK {
				succeeded.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.EqualValues(t, 1, succeeded.Load())
	assert.Equal(t, 3, ticketCount(t, b.ID))
}

func TestConcurrentBookingsNeverOversell(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 5)
	tokens := make([]string, 20)
	for i := range tokens {
		tokens[i] = app.Account(t, domain.RoleAttendee).Token
	}

	var wg sync.WaitGroup
	var created, rejected atomic.Int32
	for _, token := range tokens {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch book(t, app, token, s.bookingPayload(1)).Status {
			case http.StatusCreated:
				created.Add(1)
			case http.StatusConflict:
				rejected.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.EqualValues(t, 5, created.Load())
	assert.EqualValues(t, 15, rejected.Load())
	assert.Equal(t, 5, soldQuantity(t, s.ticket.ID))
}

func TestCancellingPendingBookingReleasesStock(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 4)
	paymentID := startPayment(t, app, attendee.Token, b.ID)

	res := app.Request(t, http.MethodPost, "/api/bookings/"+b.ID+"/cancel/", attendee.Token, nil)

	require.Equal(t, http.StatusOK, res.Status)
	assert.Equal(t, 0, soldQuantity(t, s.ticket.ID))
	assert.Equal(t, http.StatusConflict, simulate(t, app, attendee.Token, paymentID, "success").Status)
	assert.Equal(t, http.StatusConflict, app.Request(t, http.MethodPost, "/api/bookings/"+b.ID+"/cancel/", attendee.Token, nil).Status)
}

func TestConfirmedBookingCannotBeCancelled(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := mustBook(t, app, attendee.Token, s, 1)
	simulate(t, app, attendee.Token, startPayment(t, app, attendee.Token, b.ID), "success")

	res := app.Request(t, http.MethodPost, "/api/bookings/"+b.ID+"/cancel/", attendee.Token, nil)

	assert.Equal(t, http.StatusConflict, res.Status)
	assert.Equal(t, 1, soldQuantity(t, s.ticket.ID))
}

func TestBookingsAreOnlyAccessibleToTheirOwners(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	owner := app.Account(t, domain.RoleAttendee)
	stranger := app.Account(t, domain.RoleAttendee)
	otherOrganizer := app.Account(t, domain.RoleOrganizer)
	admin := app.Account(t, domain.RoleAdmin)
	b := mustBook(t, app, owner.Token, s, 1)
	paymentID := startPayment(t, app, owner.Token, b.ID)
	path := "/api/bookings/" + b.ID + "/"

	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path, stranger.Token, nil).Status)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path, otherOrganizer.Token, nil).Status)
	assert.Equal(t, http.StatusNotFound, initiatePayment(t, app, stranger.Token, b.ID).Status)
	assert.Equal(t, http.StatusNotFound, simulate(t, app, stranger.Token, paymentID, "success").Status)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodPost, path+"cancel/", stranger.Token, nil).Status)

	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, path, owner.Token, nil).Status)
	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, path, s.organizer.Token, nil).Status)
	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, path, admin.Token, nil).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path+"cancel/", s.organizer.Token, nil).Status)
}

func TestBookingListIsScopedToRole(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	mine := app.Account(t, domain.RoleAttendee)
	theirs := app.Account(t, domain.RoleAttendee)
	mustBook(t, app, mine.Token, s, 1)
	mustBook(t, app, theirs.Token, s, 1)
	otherOrganizer := app.Account(t, domain.RoleOrganizer)

	count := func(token string) int {
		res := app.Request(t, http.MethodGet, "/api/bookings/", token, nil)
		require.Equal(t, http.StatusOK, res.Status)
		var page struct {
			Total int `json:"total"`
		}
		res.Decode(&page)
		return page.Total
	}

	assert.Equal(t, 1, count(mine.Token))
	assert.Equal(t, 2, count(s.organizer.Token))
	assert.Equal(t, 0, count(otherOrganizer.Token))
	assert.Equal(t, 2, count(app.Account(t, domain.RoleAdmin).Token))
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/bookings/", app.Account(t, domain.RoleScanner).Token, nil).Status)
}

package tests

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

func assignedScanner(t *testing.T, app *testutil.App, s sale, email string) string {
	t.Helper()
	staff := createStaff(t, app, s.organizer.Token, email, "scanner")
	require.Equal(t, http.StatusOK, assignEvents(t, app, s.organizer.Token, staff.ID, s.event.ID).Status)
	return staffToken(t, app, email)
}

func scan(t *testing.T, app *testutil.App, token, code string) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPost, "/api/tickets/validate/", token, map[string]string{"code": code})
}

func soldTicketCode(t *testing.T, app *testutil.App, s sale) string {
	t.Helper()
	attendee := app.Account(t, domain.RoleAttendee)
	paidBooking(t, app, attendee.Token, s, 1)
	return listTickets(t, app, attendee.Token, "").Items[0].Code
}

func checkInCount(t *testing.T) int {
	t.Helper()
	var n int
	require.NoError(t, testPool.QueryRow(t.Context(), `SELECT count(*) FROM ticket_check_ins`).Scan(&n))
	return n
}

func TestScannerChecksInValidTicket(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	scanner := assignedScanner(t, app, s, "scanner@example.com")
	code := soldTicketCode(t, app, s)

	res := scan(t, app, scanner, code)

	require.Equal(t, http.StatusOK, res.Status)
	var body struct {
		Result string `json:"result"`
		Ticket struct {
			Status string `json:"status"`
			Code   string `json:"code"`
		} `json:"ticket"`
	}
	res.Decode(&body)
	assert.Equal(t, "checked_in", body.Result)
	assert.Equal(t, "used", body.Ticket.Status)
	assert.Empty(t, body.Ticket.Code)
	assert.Equal(t, 1, checkInCount(t))
}

func TestTicketCannotBeCheckedInTwice(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	first := assignedScanner(t, app, s, "one@example.com")
	second := assignedScanner(t, app, s, "two@example.com")
	code := soldTicketCode(t, app, s)
	require.Equal(t, http.StatusOK, scan(t, app, first, code).Status)

	again := scan(t, app, second, code)

	assert.Equal(t, http.StatusConflict, again.Status)
	assert.Contains(t, string(again.Bytes()), "already checked in")
	assert.Equal(t, 1, checkInCount(t))
}

func TestSimultaneousScansCheckTicketInOnce(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	tokens := make([]string, 5)
	for i := range tokens {
		tokens[i] = assignedScanner(t, app, s, string(rune('a'+i))+"@example.com")
	}
	code := soldTicketCode(t, app, s)

	var wg sync.WaitGroup
	var accepted, rejected atomic.Int32
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch scan(t, app, tokens[i%len(tokens)], code).Status {
			case http.StatusOK:
				accepted.Add(1)
			case http.StatusConflict:
				rejected.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.EqualValues(t, 1, accepted.Load())
	assert.EqualValues(t, 19, rejected.Load())
	assert.Equal(t, 1, checkInCount(t))
}

func TestScannerCannotValidateTicketsOfUnassignedEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	other := newSale(t, app, 1000, 10)
	foreignScanner := assignedScanner(t, app, other, "foreign@example.com")
	freeScanner := createStaff(t, app, s.organizer.Token, "free@example.com", "scanner")
	code := soldTicketCode(t, app, s)

	assert.Equal(t, http.StatusForbidden, scan(t, app, foreignScanner, code).Status)
	assert.Equal(t, http.StatusForbidden, scan(t, app, staffToken(t, app, freeScanner.Email), code).Status)
	assert.Equal(t, 0, checkInCount(t))
}

func TestInvalidTicketsAreRejected(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	scanner := assignedScanner(t, app, s, "scanner@example.com")
	code := soldTicketCode(t, app, s)

	assert.Equal(t, http.StatusNotFound, scan(t, app, scanner, "NOTATICKETCODE").Status)
	assert.Equal(t, http.StatusBadRequest, scan(t, app, scanner, "").Status)

	_, err := testPool.Exec(t.Context(), `UPDATE tickets SET status = 'cancelled'`)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, scan(t, app, scanner, code).Status)

	_, err = testPool.Exec(t.Context(), `UPDATE tickets SET status = 'valid'`)
	require.NoError(t, err)
	app.Request(t, http.MethodPost, "/api/events/"+s.event.ID+"/cancel/", s.organizer.Token, nil)
	assert.Equal(t, http.StatusConflict, scan(t, app, scanner, code).Status)
	assert.Equal(t, 0, checkInCount(t))
}

func TestManuallyTypedCodesAreNormalised(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	scanner := assignedScanner(t, app, s, "scanner@example.com")
	code := soldTicketCode(t, app, s)

	assert.Equal(t, http.StatusOK, scan(t, app, scanner, "  "+strings.ToLower(code)+" ").Status)
}

func TestOnlyScannersCanValidateTickets(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	code := soldTicketCode(t, app, s)

	assert.Equal(t, http.StatusUnauthorized, scan(t, app, "", code).Status)
	for _, role := range []domain.Role{domain.RoleAttendee, domain.RoleOrganizer, domain.RolePOS, domain.RoleAdmin} {
		assert.Equal(t, http.StatusForbidden, scan(t, app, app.Account(t, role).Token, code).Status, role)
	}
}

func TestAttendanceRecordsAreScopedByRole(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	other := newSale(t, app, 1000, 10)
	scanner := assignedScanner(t, app, s, "scanner@example.com")
	outsider := assignedScanner(t, app, other, "outsider@example.com")
	require.Equal(t, http.StatusOK, scan(t, app, scanner, soldTicketCode(t, app, s)).Status)

	total := func(token, query string) int {
		res := app.Request(t, http.MethodGet, "/api/check-ins/"+query, token, nil)
		require.Equal(t, http.StatusOK, res.Status)
		var page struct{ Total int }
		res.Decode(&page)
		return page.Total
	}

	assert.Equal(t, 1, total(scanner, ""))
	assert.Equal(t, 1, total(scanner, "?event_id="+s.event.ID))
	assert.Equal(t, 0, total(outsider, ""))
	assert.Equal(t, 1, total(s.organizer.Token, ""))
	assert.Equal(t, 0, total(other.organizer.Token, ""))
	assert.Equal(t, 1, total(app.Account(t, domain.RoleAdmin).Token, ""))
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/check-ins/", app.Account(t, domain.RoleAttendee).Token, nil).Status)
}

func TestScannersCannotSellOrManage(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	scanner := assignedScanner(t, app, s, "scanner@example.com")

	assert.Equal(t, http.StatusForbidden, posSell(t, app, scanner, s, 1).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPatch, "/api/ticket-types/"+s.ticket.ID+"/", scanner, map[string]any{"price_cents": 1}).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, "/api/events/", scanner, eventPayload("x", 48*time.Hour)).Status)
}

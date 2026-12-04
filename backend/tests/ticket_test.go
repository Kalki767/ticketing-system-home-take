package tests

import (
	"bytes"
	"image/png"
	"net/http"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type ticketBody struct {
	ID               string `json:"id"`
	Number           string `json:"number"`
	Code             string `json:"code"`
	Status           string `json:"status"`
	BookingReference string `json:"booking_reference"`
	EventTitle       string `json:"event_title"`
	Venue            string `json:"venue"`
	TicketTypeName   string `json:"ticket_type_name"`
}

type ticketPage struct {
	Items []ticketBody `json:"items"`
	Total int          `json:"total"`
}

func paidBooking(t *testing.T, app *testutil.App, token string, s sale, quantity int) bookingBody {
	t.Helper()
	b := mustBook(t, app, token, s, quantity)
	require.Equal(t, http.StatusOK, simulate(t, app, token, startPayment(t, app, token, b.ID), "success").Status)
	return b
}

func listTickets(t *testing.T, app *testutil.App, token, query string) ticketPage {
	t.Helper()
	res := app.Request(t, http.MethodGet, "/api/tickets/?"+query, token, nil)
	require.Equal(t, http.StatusOK, res.Status)
	var page ticketPage
	res.Decode(&page)
	return page
}

func TestEachTicketHasUniqueNumberAndSecretCode(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	b := paidBooking(t, app, attendee.Token, s, 4)

	page := listTickets(t, app, attendee.Token, "booking_id="+b.ID)

	require.Len(t, page.Items, 4)
	numbers, codes := map[string]bool{}, map[string]bool{}
	for _, tk := range page.Items {
		numbers[tk.Number], codes[tk.Code] = true, true
		assert.Equal(t, "valid", tk.Status)
		assert.Equal(t, b.Reference, tk.BookingReference)
		assert.Equal(t, "Summer Fest", tk.EventTitle)
		assert.Equal(t, "Skylight Hall", tk.Venue)
		assert.Equal(t, "Regular", tk.TicketTypeName)
		assert.Len(t, tk.Code, 20)
		assert.NotContains(t, tk.Code, attendee.Email)
	}
	assert.Len(t, numbers, 4)
	assert.Len(t, codes, 4)
}

func TestUnpaidBookingsHaveNoTickets(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	mustBook(t, app, attendee.Token, s, 2)

	assert.Equal(t, 0, listTickets(t, app, attendee.Token, "").Total)
}

func TestQRCodeEncodesOnlyTheTicketCode(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	attendee := app.Account(t, domain.RoleAttendee)
	paidBooking(t, app, attendee.Token, s, 2)

	decoded := map[string]bool{}
	for _, tk := range listTickets(t, app, attendee.Token, "").Items {
		res := app.Request(t, http.MethodGet, "/api/tickets/"+tk.ID+"/qr/", attendee.Token, nil)

		require.Equal(t, http.StatusOK, res.Status)
		assert.Equal(t, "image/png", res.ContentType)
		img, err := png.Decode(bytes.NewReader(res.Bytes()))
		require.NoError(t, err)
		bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
		require.NoError(t, err)
		result, err := qrcode.NewQRCodeReader().Decode(bitmap, nil)
		require.NoError(t, err)
		assert.Equal(t, tk.Code, result.GetText())
		decoded[result.GetText()] = true
	}
	assert.Len(t, decoded, 2)
}

func TestTicketsAreOnlyAccessibleToTheirHoldersAndEventStaff(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	s := newSale(t, app, 1000, 10)
	owner := app.Account(t, domain.RoleAttendee)
	stranger := app.Account(t, domain.RoleAttendee)
	otherOrganizer := app.Account(t, domain.RoleOrganizer)
	paidBooking(t, app, owner.Token, s, 1)
	tk := listTickets(t, app, owner.Token, "").Items[0]
	path := "/api/tickets/" + tk.ID + "/"

	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path, stranger.Token, nil).Status)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path+"qr/", stranger.Token, nil).Status)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path, otherOrganizer.Token, nil).Status)
	assert.Equal(t, 0, listTickets(t, app, stranger.Token, "").Total)
	assert.Equal(t, 0, listTickets(t, app, otherOrganizer.Token, "").Total)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/tickets/", app.Account(t, domain.RoleScanner).Token, nil).Status)
	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, path, "", nil).Status)

	organizerView := app.Request(t, http.MethodGet, path, s.organizer.Token, nil)
	require.Equal(t, http.StatusOK, organizerView.Status)
	var seen ticketBody
	organizerView.Decode(&seen)
	assert.Equal(t, tk.Number, seen.Number)
	assert.Empty(t, seen.Code, "organizers must not receive the secret code")
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, path+"qr/", s.organizer.Token, nil).Status)
	assert.Equal(t, 1, listTickets(t, app, s.organizer.Token, "").Total)
}

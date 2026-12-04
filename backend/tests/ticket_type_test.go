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

type ticketTypeBody struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	PriceCents        int64  `json:"price_cents"`
	TotalQuantity     int    `json:"total_quantity"`
	SoldQuantity      int    `json:"sold_quantity"`
	AvailableQuantity int    `json:"available_quantity"`
}

func ticketTypePayload(name string, priceCents int64, quantity int) map[string]any {
	return map[string]any{
		"name": name, "price_cents": priceCents, "total_quantity": quantity, "max_per_purchase": 4,
		"sale_starts_at": time.Now().Add(-time.Hour).UTC(), "sale_ends_at": time.Now().Add(24 * time.Hour).UTC(),
	}
}

func createTicketType(t *testing.T, app *testutil.App, token, eventID string, payload map[string]any) ticketTypeBody {
	t.Helper()
	res := app.Request(t, http.MethodPost, "/api/events/"+eventID+"/ticket-types/", token, payload)
	require.Equal(t, http.StatusCreated, res.Status)
	var body ticketTypeBody
	res.Decode(&body)
	return body
}

func TestOrganizerManagesTicketTypesOfOwnEventOnly(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	owner := app.Account(t, domain.RoleOrganizer)
	intruder := app.Account(t, domain.RoleOrganizer)
	attendee := app.Account(t, domain.RoleAttendee)
	e := createEvent(t, app, owner.Token, eventPayload("Gig", 48*time.Hour))
	path := "/api/events/" + e.ID + "/ticket-types/"

	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path, intruder.Token, ticketTypePayload("VIP", 5000, 10)).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path, attendee.Token, ticketTypePayload("VIP", 5000, 10)).Status)

	vip := createTicketType(t, app, owner.Token, e.ID, ticketTypePayload("VIP", 5000, 10))
	assert.Equal(t, 10, vip.AvailableQuantity)

	edit := map[string]any{"price_cents": 6000}
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPatch, "/api/ticket-types/"+vip.ID+"/", intruder.Token, edit).Status)
	res := app.Request(t, http.MethodPatch, "/api/ticket-types/"+vip.ID+"/", owner.Token, edit)
	require.Equal(t, http.StatusOK, res.Status)
	var updated ticketTypeBody
	res.Decode(&updated)
	assert.Equal(t, int64(6000), updated.PriceCents)
}

func TestTicketTypeValidation(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	e := createEvent(t, app, organizer.Token, eventPayload("Gig", 48*time.Hour))
	createTicketType(t, app, organizer.Token, e.ID, ticketTypePayload("Regular", 1000, 10))

	negativePrice := ticketTypePayload("Neg", -1, 10)
	zeroQuantity := ticketTypePayload("Zero", 1000, 0)
	fractionalPrice := ticketTypePayload("Frac", 0, 10)
	fractionalPrice["price_cents"] = 10.5
	backwards := ticketTypePayload("Backwards", 1000, 10)
	backwards["sale_ends_at"] = time.Now().Add(-2 * time.Hour).UTC()
	afterEvent := ticketTypePayload("Late", 1000, 10)
	afterEvent["sale_ends_at"] = time.Now().Add(100 * time.Hour).UTC()

	for name, payload := range map[string]map[string]any{
		"negative price": negativePrice, "zero quantity": zeroQuantity, "fractional price": fractionalPrice,
		"sale ends before start": backwards, "sale ends after event": afterEvent,
	} {
		res := app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/ticket-types/", organizer.Token, payload)
		assert.Equal(t, http.StatusBadRequest, res.Status, name)
	}

	duplicate := app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/ticket-types/", organizer.Token, ticketTypePayload("regular", 1000, 10))
	assert.Equal(t, http.StatusConflict, duplicate.Status)
}

func TestTotalQuantityCannotDropBelowSold(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	e := createEvent(t, app, organizer.Token, eventPayload("Gig", 48*time.Hour))
	tt := createTicketType(t, app, organizer.Token, e.ID, ticketTypePayload("Regular", 1000, 10))
	_, err := testPool.Exec(t.Context(), `UPDATE ticket_types SET sold_quantity = 5 WHERE id = $1`, tt.ID)
	require.NoError(t, err)

	res := app.Request(t, http.MethodPatch, "/api/ticket-types/"+tt.ID+"/", organizer.Token, map[string]any{"total_quantity": 3})

	assert.Equal(t, http.StatusBadRequest, res.Status)
}

func TestAttendeesSeeAvailabilityOnlyForVisibleEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	attendee := app.Account(t, domain.RoleAttendee)
	draft := createEvent(t, app, organizer.Token, eventPayload("Draft", 48*time.Hour))
	createTicketType(t, app, organizer.Token, draft.ID, ticketTypePayload("Regular", 1000, 10))
	live := publishedEvent(t, app, organizer.Token, "Live")
	createTicketType(t, app, organizer.Token, live.ID, ticketTypePayload("Regular", 1000, 25))

	hidden := app.Request(t, http.MethodGet, "/api/events/"+draft.ID+"/ticket-types/", attendee.Token, nil)
	visible := app.Request(t, http.MethodGet, "/api/events/"+live.ID+"/ticket-types/", attendee.Token, nil)

	assert.Equal(t, http.StatusNotFound, hidden.Status)
	require.Equal(t, http.StatusOK, visible.Status)
	var types []ticketTypeBody
	visible.Decode(&types)
	require.Len(t, types, 1)
	assert.Equal(t, 25, types[0].AvailableQuantity)
}

func TestCannotAddTicketTypesToCancelledEvent(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	e := publishedEvent(t, app, organizer.Token, "Doomed")
	app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/cancel/", organizer.Token, nil)

	res := app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/ticket-types/", organizer.Token, ticketTypePayload("Regular", 1000, 10))

	assert.Equal(t, http.StatusConflict, res.Status)
}

package tests

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type eventBody struct {
	ID          string `json:"id"`
	OrganizerID string `json:"organizer_id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Status      string `json:"status"`
}

type eventPage struct {
	Items []eventBody `json:"items"`
	Total int         `json:"total"`
}

func eventPayload(title string, startsIn time.Duration) map[string]any {
	start := time.Now().Add(startsIn).UTC().Truncate(time.Second)
	return map[string]any{
		"title": title, "description": "An event", "category": "concert", "venue": "Skylight Hall",
		"starts_at": start, "ends_at": start.Add(3 * time.Hour),
	}
}

func createEvent(t *testing.T, app *testutil.App, token string, payload map[string]any) eventBody {
	t.Helper()
	res := app.Request(t, http.MethodPost, "/api/events/", token, payload)
	require.Equal(t, http.StatusCreated, res.Status)
	var e eventBody
	res.Decode(&e)
	return e
}

func publishedEvent(t *testing.T, app *testutil.App, token, title string) eventBody {
	t.Helper()
	e := createEvent(t, app, token, eventPayload(title, 48*time.Hour))
	res := app.Request(t, http.MethodPost, fmt.Sprintf("/api/events/%s/publish/", e.ID), token, nil)
	require.Equal(t, http.StatusOK, res.Status)
	res.Decode(&e)
	return e
}

func listEvents(t *testing.T, app *testutil.App, token, query string) eventPage {
	t.Helper()
	res := app.Request(t, http.MethodGet, "/api/events/?"+query, token, nil)
	require.Equal(t, http.StatusOK, res.Status)
	var page eventPage
	res.Decode(&page)
	return page
}

func TestOnlyOrganizersCreateEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	for _, role := range []domain.Role{domain.RoleAttendee, domain.RolePOS, domain.RoleScanner, domain.RoleAdmin} {
		res := app.Request(t, http.MethodPost, "/api/events/", app.Account(t, role).Token, eventPayload("Nope", time.Hour*24))
		assert.Equal(t, http.StatusForbidden, res.Status, role)
	}
	organizer := app.Account(t, domain.RoleOrganizer)

	e := createEvent(t, app, organizer.Token, eventPayload("Jazz Night", time.Hour*24))

	assert.Equal(t, "draft", e.Status)
	assert.Equal(t, organizer.ID.String(), e.OrganizerID)
}

func TestCreateEventValidatesInput(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)

	endsBeforeStart := eventPayload("Backwards", time.Hour*24)
	endsBeforeStart["ends_at"] = time.Now().Add(time.Hour).UTC()
	inThePast := eventPayload("Past", -time.Hour*24)
	badCategory := eventPayload("Bad", time.Hour*24)
	badCategory["category"] = "party"

	for name, payload := range map[string]map[string]any{
		"ends before start": endsBeforeStart,
		"starts in past":    inThePast,
		"unknown category":  badCategory,
		"empty":             {},
	} {
		res := app.Request(t, http.MethodPost, "/api/events/", organizer.Token, payload)
		assert.Equal(t, http.StatusBadRequest, res.Status, name)
	}
}

func TestOrganizerCannotModifyAnotherOrganizersEvent(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	owner := app.Account(t, domain.RoleOrganizer)
	intruder := app.Account(t, domain.RoleOrganizer)
	e := createEvent(t, app, owner.Token, eventPayload("Mine", time.Hour*24))
	path := "/api/events/" + e.ID + "/"

	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPatch, path, intruder.Token, map[string]any{"title": "Hacked"}).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path+"publish/", intruder.Token, nil).Status)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path+"cancel/", intruder.Token, nil).Status)

	res := app.Request(t, http.MethodPatch, path, owner.Token, map[string]any{"title": "Renamed"})
	require.Equal(t, http.StatusOK, res.Status)
	var updated eventBody
	res.Decode(&updated)
	assert.Equal(t, "Renamed", updated.Title)
}

func TestDraftEventsAreHiddenFromAttendees(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	attendee := app.Account(t, domain.RoleAttendee)
	draft := createEvent(t, app, organizer.Token, eventPayload("Secret", time.Hour*24))
	live := publishedEvent(t, app, organizer.Token, "Public")

	page := listEvents(t, app, attendee.Token, "")

	require.Len(t, page.Items, 1)
	assert.Equal(t, live.ID, page.Items[0].ID)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, "/api/events/"+draft.ID+"/", attendee.Token, nil).Status)
	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, "/api/events/"+draft.ID+"/", organizer.Token, nil).Status)
	assert.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, "/api/events/"+live.ID+"/", attendee.Token, nil).Status)
}

func TestEventsRequireAuthentication(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/api/events/", "", nil).Status)
}

func TestPublishOnlyWorksOnDraftEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	e := publishedEvent(t, app, organizer.Token, "Live")

	res := app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/publish/", organizer.Token, nil)

	assert.Equal(t, http.StatusConflict, res.Status)
}

func TestCancelledEventsLeaveListingAndCannotBeEdited(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	admin := app.Account(t, domain.RoleAdmin)
	attendee := app.Account(t, domain.RoleAttendee)
	byOrganizer := publishedEvent(t, app, organizer.Token, "Cancelled by owner")
	byAdmin := publishedEvent(t, app, organizer.Token, "Cancelled by admin")

	require.Equal(t, http.StatusOK, app.Request(t, http.MethodPost, "/api/events/"+byOrganizer.ID+"/cancel/", organizer.Token, nil).Status)
	require.Equal(t, http.StatusOK, app.Request(t, http.MethodPost, "/api/events/"+byAdmin.ID+"/cancel/", admin.Token, nil).Status)

	assert.Empty(t, listEvents(t, app, attendee.Token, "").Items)
	edit := app.Request(t, http.MethodPatch, "/api/events/"+byOrganizer.ID+"/", organizer.Token, map[string]any{"title": "Late edit"})
	assert.Equal(t, http.StatusConflict, edit.Status)
	again := app.Request(t, http.MethodPost, "/api/events/"+byOrganizer.ID+"/cancel/", organizer.Token, nil)
	assert.Equal(t, http.StatusConflict, again.Status)
}

func TestEventSearchFilterAndPagination(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	attendee := app.Account(t, domain.RoleAttendee)

	rock := eventPayload("Rock Festival", 24*time.Hour)
	workshop := eventPayload("Go Workshop", 10*24*time.Hour)
	workshop["category"] = "workshop"
	for _, payload := range []map[string]any{rock, workshop} {
		e := createEvent(t, app, organizer.Token, payload)
		app.Request(t, http.MethodPost, "/api/events/"+e.ID+"/publish/", organizer.Token, nil)
	}

	assert.Equal(t, 2, listEvents(t, app, attendee.Token, "").Total)
	assert.Equal(t, 1, listEvents(t, app, attendee.Token, "q="+url.QueryEscape("ROCK")).Total)
	assert.Equal(t, 0, listEvents(t, app, attendee.Token, "q="+url.QueryEscape("100%")).Total)
	assert.Equal(t, 1, listEvents(t, app, attendee.Token, "category=workshop").Total)

	from := time.Now().Add(5 * 24 * time.Hour).Format(time.DateOnly)
	assert.Equal(t, 1, listEvents(t, app, attendee.Token, "from="+from).Total)
	to := time.Now().Add(5 * 24 * time.Hour).Format(time.DateOnly)
	assert.Equal(t, 1, listEvents(t, app, attendee.Token, "to="+to).Total)

	paged := listEvents(t, app, attendee.Token, "page=2&page_size=1")
	assert.Equal(t, 2, paged.Total)
	require.Len(t, paged.Items, 1)
	assert.Equal(t, "Go Workshop", paged.Items[0].Title)

	bad := app.Request(t, http.MethodGet, "/api/events/?category=party", attendee.Token, nil)
	assert.Equal(t, http.StatusBadRequest, bad.Status)
}

func TestOrganizerListsOnlyOwnEventsIncludingDrafts(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	mine := app.Account(t, domain.RoleOrganizer)
	other := app.Account(t, domain.RoleOrganizer)
	createEvent(t, app, mine.Token, eventPayload("My draft", 24*time.Hour))
	createEvent(t, app, other.Token, eventPayload("Their draft", 24*time.Hour))

	res := app.Request(t, http.MethodGet, "/api/organizer/events/", mine.Token, nil)

	require.Equal(t, http.StatusOK, res.Status)
	var page eventPage
	res.Decode(&page)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "My draft", page.Items[0].Title)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/admin/events/", mine.Token, nil).Status)
}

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

type staffBody struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Role     string   `json:"role"`
	EventIDs []string `json:"event_ids"`
}

func createStaff(t *testing.T, app *testutil.App, token, email, role string) staffBody {
	t.Helper()
	res := app.Request(t, http.MethodPost, "/api/organizer/staff/", token, map[string]string{
		"email": email, "password": testutil.Password, "full_name": "Staff " + role, "role": role,
	})
	require.Equal(t, http.StatusCreated, res.Status)
	var s staffBody
	res.Decode(&s)
	return s
}

func assignEvents(t *testing.T, app *testutil.App, token, staffID string, eventIDs ...string) *testutil.Result {
	t.Helper()
	return app.Request(t, http.MethodPut, "/api/organizer/staff/"+staffID+"/events/", token, map[string]any{"event_ids": eventIDs})
}

func staffToken(t *testing.T, app *testutil.App, email string) string {
	t.Helper()
	var s session
	res := login(app, t, email)
	require.Equal(t, http.StatusOK, res.Status)
	res.Decode(&s)
	return s.Token
}

func TestOrganizerCreatesPOSAndScannerAccountsThatCanLogIn(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)

	pos := createStaff(t, app, organizer.Token, "pos@example.com", "pos")
	scanner := createStaff(t, app, organizer.Token, "scanner@example.com", "scanner")

	assert.Equal(t, "pos", pos.Role)
	assert.Equal(t, "scanner", scanner.Role)
	me := app.Request(t, http.MethodGet, "/api/auth/me/", staffToken(t, app, "pos@example.com"), nil)
	var user struct{ Role string }
	me.Decode(&user)
	assert.Equal(t, "pos", user.Role)
}

func TestStaffCreationRules(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	createStaff(t, app, organizer.Token, "pos@example.com", "pos")
	payload := func(email, role string) map[string]string {
		return map[string]string{"email": email, "password": testutil.Password, "full_name": "X", "role": role}
	}

	assert.Equal(t, http.StatusBadRequest, app.Request(t, http.MethodPost, "/api/organizer/staff/", organizer.Token, payload("a@example.com", "admin")).Status)
	assert.Equal(t, http.StatusConflict, app.Request(t, http.MethodPost, "/api/organizer/staff/", organizer.Token, payload("pos@example.com", "pos")).Status)
	for _, role := range []domain.Role{domain.RoleAttendee, domain.RolePOS, domain.RoleScanner, domain.RoleAdmin} {
		res := app.Request(t, http.MethodPost, "/api/organizer/staff/", app.Account(t, role).Token, payload("b@example.com", "pos"))
		assert.Equal(t, http.StatusForbidden, res.Status, role)
	}
}

func TestOrganizerAssignsStaffOnlyToOwnEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	owner := app.Account(t, domain.RoleOrganizer)
	rival := app.Account(t, domain.RoleOrganizer)
	mine := publishedEvent(t, app, owner.Token, "Mine")
	theirs := publishedEvent(t, app, rival.Token, "Theirs")
	pos := createStaff(t, app, owner.Token, "pos@example.com", "pos")

	assert.Equal(t, http.StatusForbidden, assignEvents(t, app, owner.Token, pos.ID, theirs.ID).Status)
	assert.Equal(t, http.StatusNotFound, assignEvents(t, app, rival.Token, pos.ID, theirs.ID).Status)

	res := assignEvents(t, app, owner.Token, pos.ID, mine.ID, mine.ID)
	require.Equal(t, http.StatusOK, res.Status)
	var assigned staffBody
	res.Decode(&assigned)
	assert.Equal(t, []string{mine.ID}, assigned.EventIDs)

	cleared := assignEvents(t, app, owner.Token, pos.ID)
	cleared.Decode(&assigned)
	assert.Empty(t, assigned.EventIDs)
}

func TestStaffListIsScopedToOrganizer(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	owner := app.Account(t, domain.RoleOrganizer)
	rival := app.Account(t, domain.RoleOrganizer)
	createStaff(t, app, owner.Token, "pos@example.com", "pos")
	createStaff(t, app, owner.Token, "scanner@example.com", "scanner")
	createStaff(t, app, rival.Token, "other@example.com", "pos")

	count := func(token, query string) int {
		res := app.Request(t, http.MethodGet, "/api/organizer/staff/"+query, token, nil)
		require.Equal(t, http.StatusOK, res.Status)
		var page struct{ Total int }
		res.Decode(&page)
		return page.Total
	}

	assert.Equal(t, 2, count(owner.Token, ""))
	assert.Equal(t, 1, count(owner.Token, "?role=scanner"))
	assert.Equal(t, 1, count(rival.Token, ""))
}

func TestStaffSeeOnlyTheirAssignedPublishedEvents(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	organizer := app.Account(t, domain.RoleOrganizer)
	assigned := publishedEvent(t, app, organizer.Token, "Assigned")
	publishedEvent(t, app, organizer.Token, "Not assigned")
	draft := createEvent(t, app, organizer.Token, eventPayload("Draft", 48*time.Hour))
	pos := createStaff(t, app, organizer.Token, "pos@example.com", "pos")
	assignEvents(t, app, organizer.Token, pos.ID, assigned.ID, draft.ID)

	res := app.Request(t, http.MethodGet, "/api/staff/events/", staffToken(t, app, "pos@example.com"), nil)

	require.Equal(t, http.StatusOK, res.Status)
	var events []eventBody
	res.Decode(&events)
	require.Len(t, events, 1)
	assert.Equal(t, assigned.ID, events[0].ID)
	assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/staff/events/", app.Account(t, domain.RoleAttendee).Token, nil).Status)
}

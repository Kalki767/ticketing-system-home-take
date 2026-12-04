package tests

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/tests/testutil"
)

type organizerBody struct {
	ID               string `json:"id"`
	Status           string `json:"status"`
	OrganizationName string `json:"organization_name"`
}

func registerOrganizer(t *testing.T, app *testutil.App, email string) organizerBody {
	t.Helper()
	res := app.Request(t, http.MethodPost, "/api/auth/register-organizer/", "", map[string]string{
		"email": email, "password": testutil.Password, "full_name": "Olive Organizer",
		"organization_name": "Olive Events", "phone": "+251900000000",
	})
	require.Equal(t, http.StatusCreated, res.Status)
	var body organizerBody
	res.Decode(&body)
	return body
}

func login(app *testutil.App, t *testing.T, email string) *testutil.Result {
	return app.Request(t, http.MethodPost, "/api/auth/login/", "",
		map[string]string{"email": email, "password": testutil.Password})
}

func TestPendingOrganizerCannotLogIn(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	org := registerOrganizer(t, app, "olive@example.com")

	assert.Equal(t, "pending", org.Status)
	assert.Equal(t, http.StatusForbidden, login(app, t, "olive@example.com").Status)
}

func TestAdminApprovesOrganizer(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	org := registerOrganizer(t, app, "olive@example.com")

	res := app.Request(t, http.MethodPost, fmt.Sprintf("/api/admin/organizers/%s/approve/", org.ID), admin.Token, nil)

	require.Equal(t, http.StatusNoContent, res.Status)
	assert.Equal(t, http.StatusOK, login(app, t, "olive@example.com").Status)
}

func TestAdminRejectsOrganizer(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	org := registerOrganizer(t, app, "olive@example.com")

	res := app.Request(t, http.MethodPost, fmt.Sprintf("/api/admin/organizers/%s/reject/", org.ID), admin.Token, nil)

	require.Equal(t, http.StatusNoContent, res.Status)
	assert.Equal(t, http.StatusForbidden, login(app, t, "olive@example.com").Status)
}

func TestReviewedOrganizerCannotBeReviewedAgain(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	org := registerOrganizer(t, app, "olive@example.com")
	path := fmt.Sprintf("/api/admin/organizers/%s/approve/", org.ID)
	app.Request(t, http.MethodPost, path, admin.Token, nil)

	res := app.Request(t, http.MethodPost, path, admin.Token, nil)

	assert.Equal(t, http.StatusConflict, res.Status)
}

func TestAdminEndpointsRejectOtherRoles(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	org := registerOrganizer(t, app, "olive@example.com")
	path := fmt.Sprintf("/api/admin/organizers/%s/approve/", org.ID)

	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodPost, path, "", nil).Status)
	for _, role := range []domain.Role{domain.RoleAttendee, domain.RoleOrganizer, domain.RolePOS, domain.RoleScanner} {
		account := app.Account(t, role)
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodPost, path, account.Token, nil).Status, role)
		assert.Equal(t, http.StatusForbidden, app.Request(t, http.MethodGet, "/api/admin/organizers/", account.Token, nil).Status, role)
	}
}

func TestAdminListsOrganizersByStatus(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	registerOrganizer(t, app, "one@example.com")
	approved := registerOrganizer(t, app, "two@example.com")
	app.Request(t, http.MethodPost, fmt.Sprintf("/api/admin/organizers/%s/approve/", approved.ID), admin.Token, nil)

	res := app.Request(t, http.MethodGet, "/api/admin/organizers/?status=pending", admin.Token, nil)

	require.Equal(t, http.StatusOK, res.Status)
	var page struct {
		Items []organizerBody `json:"items"`
		Total int             `json:"total"`
	}
	res.Decode(&page)
	assert.Equal(t, 1, page.Total)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "pending", page.Items[0].Status)
	assert.Equal(t, http.StatusBadRequest, app.Request(t, http.MethodGet, "/api/admin/organizers/?status=bogus", admin.Token, nil).Status)
}

func TestOrganizerUpdatesOwnProfile(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	admin := app.Account(t, domain.RoleAdmin)
	org := registerOrganizer(t, app, "olive@example.com")
	app.Request(t, http.MethodPost, fmt.Sprintf("/api/admin/organizers/%s/approve/", org.ID), admin.Token, nil)
	var s session
	login(app, t, "olive@example.com").Decode(&s)

	res := app.Request(t, http.MethodPatch, "/api/organizer/profile/", s.Token, map[string]string{
		"full_name": "Olive O.", "organization_name": "Olive Live", "phone": "",
	})

	require.Equal(t, http.StatusOK, res.Status)
	var updated organizerBody
	res.Decode(&updated)
	assert.Equal(t, "Olive Live", updated.OrganizationName)
}

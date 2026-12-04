package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ticketing/tests/testutil"
)

type session struct {
	Token string `json:"token"`
	User  struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

func registerPayload(email string) map[string]string {
	return map[string]string{"email": email, "password": "password123", "full_name": "Ann Attendee"}
}

func TestRegisterCreatesAttendeeAndReturnsToken(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	res := app.Request(t, http.MethodPost, "/api/auth/register/", "", registerPayload("Ann@Example.com"))

	require.Equal(t, http.StatusCreated, res.Status)
	var s session
	res.Decode(&s)
	assert.NotEmpty(t, s.Token)
	assert.Equal(t, "ann@example.com", s.User.Email)
	assert.Equal(t, "attendee", s.User.Role)
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	app.Request(t, http.MethodPost, "/api/auth/register/", "", registerPayload("ann@example.com"))

	res := app.Request(t, http.MethodPost, "/api/auth/register/", "", registerPayload("ANN@example.com"))

	assert.Equal(t, http.StatusConflict, res.Status)
}

func TestRegisterValidatesInput(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	res := app.Request(t, http.MethodPost, "/api/auth/register/", "",
		map[string]string{"email": "not-an-email", "password": "short"})

	assert.Equal(t, http.StatusBadRequest, res.Status)
	assert.Equal(t, "invalid_request", res.ErrorCode())
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	app.Request(t, http.MethodPost, "/api/auth/register/", "", registerPayload("ann@example.com"))

	res := app.Request(t, http.MethodPost, "/api/auth/login/", "",
		map[string]string{"email": "ann@example.com", "password": "wrong-password"})

	assert.Equal(t, http.StatusUnauthorized, res.Status)
}

func TestMeRequiresValidToken(t *testing.T) {
	app := testutil.NewApp(t, testPool)

	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/api/auth/me/", "", nil).Status)
	assert.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/api/auth/me/", "garbage", nil).Status)
}

func TestLoginThenMeReturnsCurrentUser(t *testing.T) {
	app := testutil.NewApp(t, testPool)
	app.Request(t, http.MethodPost, "/api/auth/register/", "", registerPayload("ann@example.com"))

	login := app.Request(t, http.MethodPost, "/api/auth/login/", "",
		map[string]string{"email": "ann@example.com", "password": "password123"})
	require.Equal(t, http.StatusOK, login.Status)
	var s session
	login.Decode(&s)

	me := app.Request(t, http.MethodGet, "/api/auth/me/", s.Token, nil)

	require.Equal(t, http.StatusOK, me.Status)
	var user struct{ Email string }
	me.Decode(&user)
	assert.Equal(t, "ann@example.com", user.Email)
}

package testutil

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"ticketing/domain"
	"ticketing/infrastructure/repository"
	"ticketing/infrastructure/security"
)

const Password = "password123"

type Account struct {
	ID    uuid.UUID
	Email string
	Token string
}

// Account inserts an active user with the given role and signs them in.
func (a *App) Account(t *testing.T, role domain.Role) Account {
	t.Helper()
	user := a.createUser(t, role, domain.UserActive)
	return Account{ID: user.ID, Email: user.Email, Token: a.login(t, user.Email)}
}

func (a *App) createUser(t *testing.T, role domain.Role, status domain.UserStatus) *domain.User {
	t.Helper()
	hash, err := security.PasswordHasher{}.Hash(Password)
	require.NoError(t, err)
	user := &domain.User{
		Email:        string(role) + "-" + uuid.NewString() + "@example.com",
		PasswordHash: hash,
		FullName:     "Test " + string(role),
		Role:         role,
		Status:       status,
	}
	require.NoError(t, repository.NewUserRepository(a.Pool).Create(context.Background(), user))
	return user
}

func (a *App) login(t *testing.T, email string) string {
	t.Helper()
	res := a.Request(t, http.MethodPost, "/api/auth/login/", "", map[string]string{"email": email, "password": Password})
	require.Equal(t, http.StatusOK, res.Status)
	var body struct {
		Token string `json:"token"`
	}
	res.Decode(&body)
	return body.Token
}

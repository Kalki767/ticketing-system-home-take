package middleware

import (
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"ticketing/delivery/response"
	"ticketing/domain"
	"ticketing/shared"
)

const principalKey = "principal"

type TokenVerifier interface {
	Verify(token string) (domain.Principal, error)
}

func Authenticate(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			response.Fail(c, shared.Unauthorized("missing bearer token"))
			return
		}
		principal, err := verifier.Verify(raw)
		if err != nil {
			response.Fail(c, shared.Unauthorized("invalid or expired token"))
			return
		}
		c.Set(principalKey, principal)
		c.Next()
	}
}

func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, CurrentPrincipal(c).Role) {
			response.Fail(c, shared.Forbidden("your role cannot access this resource"))
			return
		}
		c.Next()
	}
}

func CurrentPrincipal(c *gin.Context) domain.Principal {
	return c.MustGet(principalKey).(domain.Principal)
}

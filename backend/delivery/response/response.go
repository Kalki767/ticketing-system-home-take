package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ticketing/shared"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any)      { c.JSON(http.StatusOK, data) }
func Created(c *gin.Context, data any) { c.JSON(http.StatusCreated, data) }

func Fail(c *gin.Context, err error) {
	var appErr *shared.Error
	if !errors.As(err, &appErr) {
		slog.Error("unhandled error", "path", c.FullPath(), "err", err)
		write(c, http.StatusInternalServerError, "internal_error", "internal server error")
		return
	}
	switch appErr.Kind {
	case shared.KindInvalid:
		write(c, http.StatusBadRequest, "invalid_request", appErr.Message)
	case shared.KindUnauthorized:
		write(c, http.StatusUnauthorized, "unauthorized", appErr.Message)
	case shared.KindForbidden:
		write(c, http.StatusForbidden, "forbidden", appErr.Message)
	case shared.KindNotFound:
		write(c, http.StatusNotFound, "not_found", appErr.Message)
	case shared.KindConflict:
		write(c, http.StatusConflict, "conflict", appErr.Message)
	}
}

func RateLimited(c *gin.Context) {
	write(c, http.StatusTooManyRequests, "rate_limited", "too many requests, try again later")
}

func write(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{errorDetail{code, message}})
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
)

// api drives the real HTTP handlers in-process and remembers the first failure.
type api struct {
	engine *gin.Engine
	err    error
}

type session struct {
	Token string `json:"token"`
}

type idBody struct {
	ID string `json:"id"`
}

func call[T any](a *api, method, path, token string, body any) T {
	var out T
	if a.err != nil {
		return out
	}
	payload, err := json.Marshal(body)
	if err != nil {
		a.err = err
		return out
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.engine.ServeHTTP(rec, req)

	if rec.Code >= http.StatusBadRequest {
		a.err = fmt.Errorf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		return out
	}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			a.err = fmt.Errorf("%s %s: decode response: %w", method, path, err)
		}
	}
	return out
}

func (a *api) login(email string) string {
	return call[session](a, http.MethodPost, "/api/auth/login/", "", map[string]string{
		"email": email, "password": demoPassword,
	}).Token
}

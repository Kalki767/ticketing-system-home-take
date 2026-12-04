package handler

import (
	"github.com/gin-gonic/gin"

	"ticketing/application/auth"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
)

type AuthHandler struct {
	service *auth.Service
}

func NewAuthHandler(service *auth.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if !bindJSON(c, &req) {
		return
	}
	session, err := h.service.RegisterAttendee(c.Request.Context(), auth.RegisterInput{
		Email: req.Email, Password: req.Password, FullName: req.FullName,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, toSessionResponse(session))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if !bindJSON(c, &req) {
		return
	}
	session, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, toSessionResponse(session))
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, err := h.service.Profile(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewUserResponse(user))
}

func toSessionResponse(s *auth.Session) dto.SessionResponse {
	return dto.SessionResponse{Token: s.Token, User: dto.NewUserResponse(s.User)}
}

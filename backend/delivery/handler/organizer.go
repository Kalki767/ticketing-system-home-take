package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/auth"
	"ticketing/application/organizer"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/domain"
	"ticketing/shared"
)

type OrganizerHandler struct {
	service *organizer.Service
}

func NewOrganizerHandler(service *organizer.Service) *OrganizerHandler {
	return &OrganizerHandler{service: service}
}

func (h *OrganizerHandler) Register(c *gin.Context) {
	var req dto.RegisterOrganizerRequest
	if !bindJSON(c, &req) {
		return
	}
	org, err := h.service.Register(c.Request.Context(), organizer.RegisterInput{
		Account:          auth.RegisterInput{Email: req.Email, Password: req.Password, FullName: req.FullName},
		OrganizationName: req.OrganizationName,
		Phone:            req.Phone,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewOrganizerResponse(*org))
}

func (h *OrganizerHandler) Profile(c *gin.Context) {
	org, err := h.service.Profile(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewOrganizerResponse(*org))
}

func (h *OrganizerHandler) UpdateProfile(c *gin.Context) {
	var req dto.UpdateOrganizerProfileRequest
	if !bindJSON(c, &req) {
		return
	}
	org, err := h.service.UpdateProfile(c.Request.Context(), middleware.CurrentPrincipal(c).UserID,
		req.FullName, req.OrganizationName, req.Phone)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewOrganizerResponse(*org))
}

func (h *OrganizerHandler) AdminList(c *gin.Context) {
	status := domain.UserStatus(c.Query("status"))
	switch status {
	case "", domain.UserPending, domain.UserActive, domain.UserRejected:
	default:
		response.Fail(c, shared.Invalid("status must be one of: pending, active, rejected"))
		return
	}
	page, err := h.service.List(c.Request.Context(), status, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewOrganizerResponse))
}

func (h *OrganizerHandler) Approve(c *gin.Context) { h.review(c, h.service.Approve) }
func (h *OrganizerHandler) Reject(c *gin.Context)  { h.review(c, h.service.Reject) }

func (h *OrganizerHandler) review(c *gin.Context, action func(ctx context.Context, id uuid.UUID) error) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := action(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

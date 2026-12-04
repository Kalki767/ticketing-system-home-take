package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/checkin"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/shared"
)

type CheckInHandler struct {
	service *checkin.Service
}

func NewCheckInHandler(service *checkin.Service) *CheckInHandler {
	return &CheckInHandler{service: service}
}

func (h *CheckInHandler) Validate(c *gin.Context) {
	var req dto.ValidateTicketRequest
	if !bindJSON(c, &req) {
		return
	}
	principal := middleware.CurrentPrincipal(c)
	result, err := h.service.Validate(c.Request.Context(), principal, req.Code)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewValidationResponse(result, principal))
}

func (h *CheckInHandler) List(c *gin.Context) {
	var eventID *uuid.UUID
	if raw := c.Query("event_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			response.Fail(c, shared.Invalid("event_id must be a valid id"))
			return
		}
		eventID = &id
	}
	page, err := h.service.List(c.Request.Context(), middleware.CurrentPrincipal(c), eventID, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewCheckInResponse))
}

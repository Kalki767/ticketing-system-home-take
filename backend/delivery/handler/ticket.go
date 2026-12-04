package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/ticket"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/shared"
)

type TicketHandler struct {
	service *ticket.Service
}

func NewTicketHandler(service *ticket.Service) *TicketHandler {
	return &TicketHandler{service: service}
}

func (h *TicketHandler) List(c *gin.Context) {
	var bookingID *uuid.UUID
	if raw := c.Query("booking_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			response.Fail(c, shared.Invalid("booking_id must be a valid id"))
			return
		}
		bookingID = &id
	}
	principal := middleware.CurrentPrincipal(c)
	page, err := h.service.List(c.Request.Context(), principal, bookingID, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewTicketResponse(principal)))
}

func (h *TicketHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	principal := middleware.CurrentPrincipal(c)
	t, err := h.service.Get(c.Request.Context(), principal, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewTicketResponse(principal)(*t))
}

func (h *TicketHandler) QRCode(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	png, err := h.service.QRCode(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Data(http.StatusOK, "image/png", png)
}

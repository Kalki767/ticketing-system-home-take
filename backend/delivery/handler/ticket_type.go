package handler

import (
	"github.com/gin-gonic/gin"

	"ticketing/application/tickettype"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
)

type TicketTypeHandler struct {
	service *tickettype.Service
}

func NewTicketTypeHandler(service *tickettype.Service) *TicketTypeHandler {
	return &TicketTypeHandler{service: service}
}

func (h *TicketTypeHandler) Create(c *gin.Context) {
	eventID, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.CreateTicketTypeRequest
	if !bindJSON(c, &req) {
		return
	}
	t, err := h.service.Create(c.Request.Context(), middleware.CurrentPrincipal(c), eventID, tickettype.CreateInput{
		Name: req.Name, PriceCents: req.PriceCents, TotalQuantity: req.TotalQuantity,
		SaleStartsAt: req.SaleStartsAt, SaleEndsAt: req.SaleEndsAt, MaxPerPurchase: req.MaxPerPurchase,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewTicketTypeResponse(*t))
}

func (h *TicketTypeHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateTicketTypeRequest
	if !bindJSON(c, &req) {
		return
	}
	t, err := h.service.Update(c.Request.Context(), middleware.CurrentPrincipal(c), id, tickettype.UpdateInput{
		Name: req.Name, PriceCents: req.PriceCents, TotalQuantity: req.TotalQuantity,
		SaleStartsAt: req.SaleStartsAt, SaleEndsAt: req.SaleEndsAt, MaxPerPurchase: req.MaxPerPurchase,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewTicketTypeResponse(*t))
}

func (h *TicketTypeHandler) List(c *gin.Context) {
	eventID, ok := pathID(c, "id")
	if !ok {
		return
	}
	types, err := h.service.List(c.Request.Context(), middleware.CurrentPrincipal(c), eventID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	items := make([]dto.TicketTypeResponse, 0, len(types))
	for _, t := range types {
		items = append(items, dto.NewTicketTypeResponse(t))
	}
	response.OK(c, items)
}

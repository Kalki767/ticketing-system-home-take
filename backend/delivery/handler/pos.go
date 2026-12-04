package handler

import (
	"github.com/gin-gonic/gin"

	"ticketing/application/booking"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
)

type POSHandler struct {
	service *booking.Service
}

func NewPOSHandler(service *booking.Service) *POSHandler {
	return &POSHandler{service: service}
}

func (h *POSHandler) Sell(c *gin.Context) {
	var req dto.CreatePOSSaleRequest
	if !bindJSON(c, &req) {
		return
	}
	lines := make([]booking.Line, 0, len(req.Items))
	for _, item := range req.Items {
		lines = append(lines, booking.Line{TicketTypeID: item.TicketTypeID, Quantity: item.Quantity})
	}
	sale, err := h.service.SellPOS(c.Request.Context(), middleware.CurrentPrincipal(c), booking.POSSaleInput{
		EventID: req.EventID, Lines: lines, CustomerName: req.CustomerName,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewBookingResponse(*sale))
}

func (h *POSHandler) List(c *gin.Context) {
	page, err := h.service.ListPOSSales(c.Request.Context(), middleware.CurrentPrincipal(c), pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewBookingResponse))
}

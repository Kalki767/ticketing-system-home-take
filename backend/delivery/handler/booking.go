package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/booking"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/domain"
)

type BookingHandler struct {
	service *booking.Service
}

func NewBookingHandler(service *booking.Service) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) Create(c *gin.Context) {
	var req dto.CreateBookingRequest
	if !bindJSON(c, &req) {
		return
	}
	lines := make([]booking.Line, 0, len(req.Items))
	for _, item := range req.Items {
		lines = append(lines, booking.Line{TicketTypeID: item.TicketTypeID, Quantity: item.Quantity})
	}
	b, err := h.service.Create(c.Request.Context(), middleware.CurrentPrincipal(c),
		booking.CreateInput{EventID: req.EventID, Lines: lines})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewBookingResponse(*b))
}

func (h *BookingHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	b, err := h.service.Get(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewBookingResponse(*b))
}

func (h *BookingHandler) List(c *gin.Context) {
	page, err := h.service.List(c.Request.Context(), middleware.CurrentPrincipal(c), pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewBookingResponse))
}

func (h *BookingHandler) Cancel(c *gin.Context) {
	h.byBookingID(c, h.service.Cancel)
}

func (h *BookingHandler) InitiatePayment(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	payment, err := h.service.InitiatePayment(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewPaymentResponse(*payment))
}

func (h *BookingHandler) SimulatePayment(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.SimulatePaymentRequest
	if !bindJSON(c, &req) {
		return
	}
	b, err := h.service.SimulatePayment(c.Request.Context(), middleware.CurrentPrincipal(c), id, req.Result == "success")
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewBookingResponse(*b))
}

func (h *BookingHandler) byBookingID(c *gin.Context, action func(context.Context, domain.Principal, uuid.UUID) (*domain.Booking, error)) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	b, err := action(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewBookingResponse(*b))
}

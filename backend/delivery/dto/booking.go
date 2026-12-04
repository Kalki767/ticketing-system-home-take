package dto

import (
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
)

type BookingItemRequest struct {
	TicketTypeID uuid.UUID `json:"ticket_type_id" binding:"required"`
	Quantity     int       `json:"quantity" binding:"required,gte=1,lte=100"`
}

type CreateBookingRequest struct {
	EventID uuid.UUID            `json:"event_id" binding:"required"`
	Items   []BookingItemRequest `json:"items" binding:"required,min=1,max=20,dive"`
}

type SimulatePaymentRequest struct {
	Result string `json:"result" binding:"required,oneof=success failure"`
}

type BookingItemResponse struct {
	TicketTypeID   string `json:"ticket_type_id"`
	TicketTypeName string `json:"ticket_type_name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	SubtotalCents  int64  `json:"subtotal_cents"`
}

type PaymentResponse struct {
	ID          string    `json:"id"`
	BookingID   string    `json:"booking_id"`
	Method      string    `json:"method"`
	Status      string    `json:"status"`
	AmountCents int64     `json:"amount_cents"`
	CreatedAt   time.Time `json:"created_at"`
}

type BookingResponse struct {
	ID           string                `json:"id"`
	Reference    string                `json:"reference"`
	EventID      string                `json:"event_id"`
	EventTitle   string                `json:"event_title"`
	Channel      string                `json:"channel"`
	Status       string                `json:"status"`
	TotalCents   int64                 `json:"total_cents"`
	CustomerName string                `json:"customer_name"`
	Items        []BookingItemResponse `json:"items"`
	Payment      *PaymentResponse      `json:"payment"`
	CreatedAt    time.Time             `json:"created_at"`
}

func NewPaymentResponse(p domain.Payment) PaymentResponse {
	return PaymentResponse{
		ID:          p.ID.String(),
		BookingID:   p.BookingID.String(),
		Method:      string(p.Method),
		Status:      string(p.Status),
		AmountCents: p.AmountCents,
		CreatedAt:   p.CreatedAt,
	}
}

func NewBookingResponse(b domain.Booking) BookingResponse {
	items := make([]BookingItemResponse, 0, len(b.Items))
	for _, it := range b.Items {
		items = append(items, BookingItemResponse{
			TicketTypeID:   it.TicketTypeID.String(),
			TicketTypeName: it.TicketTypeName,
			Quantity:       it.Quantity,
			UnitPriceCents: it.UnitPriceCents,
			SubtotalCents:  it.UnitPriceCents * int64(it.Quantity),
		})
	}
	res := BookingResponse{
		ID:           b.ID.String(),
		Reference:    b.Reference,
		EventID:      b.EventID.String(),
		EventTitle:   b.EventTitle,
		Channel:      string(b.Channel),
		Status:       string(b.Status),
		TotalCents:   b.TotalCents,
		CustomerName: b.CustomerName,
		Items:        items,
		CreatedAt:    b.CreatedAt,
	}
	if b.Payment != nil {
		payment := NewPaymentResponse(*b.Payment)
		res.Payment = &payment
	}
	return res
}

type CreatePOSSaleRequest struct {
	EventID      uuid.UUID            `json:"event_id" binding:"required"`
	Items        []BookingItemRequest `json:"items" binding:"required,min=1,max=20,dive"`
	CustomerName string               `json:"customer_name" binding:"max=100"`
}

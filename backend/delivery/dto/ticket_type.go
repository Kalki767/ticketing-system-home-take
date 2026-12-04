package dto

import (
	"time"

	"ticketing/domain"
)

type CreateTicketTypeRequest struct {
	Name           string    `json:"name" binding:"required,max=100"`
	PriceCents     int64     `json:"price_cents" binding:"gte=0"`
	TotalQuantity  int       `json:"total_quantity" binding:"required,gte=1,max=100000"`
	SaleStartsAt   time.Time `json:"sale_starts_at" binding:"required"`
	SaleEndsAt     time.Time `json:"sale_ends_at" binding:"required"`
	MaxPerPurchase int       `json:"max_per_purchase" binding:"required,gte=1,max=100"`
}

type UpdateTicketTypeRequest struct {
	Name           *string    `json:"name" binding:"omitempty,min=1,max=100"`
	PriceCents     *int64     `json:"price_cents" binding:"omitempty,gte=0"`
	TotalQuantity  *int       `json:"total_quantity" binding:"omitempty,gte=1,max=100000"`
	SaleStartsAt   *time.Time `json:"sale_starts_at"`
	SaleEndsAt     *time.Time `json:"sale_ends_at"`
	MaxPerPurchase *int       `json:"max_per_purchase" binding:"omitempty,gte=1,max=100"`
}

type TicketTypeResponse struct {
	ID                string    `json:"id"`
	EventID           string    `json:"event_id"`
	Name              string    `json:"name"`
	PriceCents        int64     `json:"price_cents"`
	TotalQuantity     int       `json:"total_quantity"`
	SoldQuantity      int       `json:"sold_quantity"`
	AvailableQuantity int       `json:"available_quantity"`
	SaleStartsAt      time.Time `json:"sale_starts_at"`
	SaleEndsAt        time.Time `json:"sale_ends_at"`
	MaxPerPurchase    int       `json:"max_per_purchase"`
}

func NewTicketTypeResponse(t domain.TicketType) TicketTypeResponse {
	return TicketTypeResponse{
		ID:                t.ID.String(),
		EventID:           t.EventID.String(),
		Name:              t.Name,
		PriceCents:        t.PriceCents,
		TotalQuantity:     t.TotalQuantity,
		SoldQuantity:      t.SoldQuantity,
		AvailableQuantity: t.Available(),
		SaleStartsAt:      t.SaleStartsAt,
		SaleEndsAt:        t.SaleEndsAt,
		MaxPerPurchase:    t.MaxPerPurchase,
	}
}

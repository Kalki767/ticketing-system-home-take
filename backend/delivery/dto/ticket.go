package dto

import (
	"time"

	"ticketing/domain"
)

type TicketResponse struct {
	ID               string    `json:"id"`
	Number           string    `json:"number"`
	Code             string    `json:"code,omitempty"`
	Status           string    `json:"status"`
	BookingID        string    `json:"booking_id"`
	BookingReference string    `json:"booking_reference"`
	EventID          string    `json:"event_id"`
	EventTitle       string    `json:"event_title"`
	Venue            string    `json:"venue"`
	StartsAt         time.Time `json:"starts_at"`
	TicketTypeName   string    `json:"ticket_type_name"`
}

// NewTicketResponse exposes the secret code only to the ticket's holder.
func NewTicketResponse(viewer domain.Principal) func(domain.TicketView) TicketResponse {
	return func(t domain.TicketView) TicketResponse {
		res := TicketResponse{
			ID:               t.ID.String(),
			Number:           t.Number,
			Status:           string(t.Status),
			BookingID:        t.BookingID.String(),
			BookingReference: t.BookingReference,
			EventID:          t.EventID.String(),
			EventTitle:       t.EventTitle,
			Venue:            t.Venue,
			StartsAt:         t.StartsAt,
			TicketTypeName:   t.TicketTypeName,
		}
		if t.HeldBy(viewer) {
			res.Code = t.Code
		}
		return res
	}
}

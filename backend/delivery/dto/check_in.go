package dto

import (
	"time"

	"ticketing/application/checkin"
	"ticketing/domain"
)

type ValidateTicketRequest struct {
	Code string `json:"code" binding:"required,max=64"`
}

type ValidationResponse struct {
	Result      string         `json:"result"`
	CheckedInAt time.Time      `json:"checked_in_at"`
	Ticket      TicketResponse `json:"ticket"`
}

type CheckInResponse struct {
	ID             string    `json:"id"`
	TicketID       string    `json:"ticket_id"`
	TicketNumber   string    `json:"ticket_number"`
	TicketTypeName string    `json:"ticket_type_name"`
	EventID        string    `json:"event_id"`
	ScannerName    string    `json:"scanner_name"`
	CheckedInAt    time.Time `json:"checked_in_at"`
}

func NewValidationResponse(r *checkin.Result, viewer domain.Principal) ValidationResponse {
	return ValidationResponse{
		Result:      "checked_in",
		CheckedInAt: r.CheckedInAt,
		Ticket:      NewTicketResponse(viewer)(*r.Ticket),
	}
}

func NewCheckInResponse(c domain.CheckIn) CheckInResponse {
	return CheckInResponse{
		ID:             c.ID.String(),
		TicketID:       c.TicketID.String(),
		TicketNumber:   c.TicketNumber,
		TicketTypeName: c.TicketTypeName,
		EventID:        c.EventID.String(),
		ScannerName:    c.ScannerName,
		CheckedInAt:    c.CheckedInAt,
	}
}

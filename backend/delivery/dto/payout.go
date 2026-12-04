package dto

import (
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
)

type CreatePayoutAccountRequest struct {
	BankName      string `json:"bank_name" binding:"required,max=100"`
	AccountName   string `json:"account_name" binding:"required,max=100"`
	AccountNumber string `json:"account_number" binding:"required,min=4,max=34"`
}

type CreatePayoutRequest struct {
	PayoutAccountID uuid.UUID `json:"payout_account_id" binding:"required"`
	AmountCents     int64     `json:"amount_cents" binding:"required,gt=0"`
}

type ReviewPayoutRequest struct {
	Notes string `json:"notes" binding:"max=500"`
}

type PayoutAccountResponse struct {
	ID                  string    `json:"id"`
	BankName            string    `json:"bank_name"`
	AccountName         string    `json:"account_name"`
	AccountNumberMasked string    `json:"account_number_masked"`
	CreatedAt           time.Time `json:"created_at"`
}

type PayoutRequestResponse struct {
	ID               string     `json:"id"`
	OrganizerID      string     `json:"organizer_id"`
	OrganizationName string     `json:"organization_name"`
	PayoutAccountID  string     `json:"payout_account_id"`
	BankName         string     `json:"bank_name"`
	AccountLast4     string     `json:"account_last4"`
	AmountCents      int64      `json:"amount_cents"`
	Status           string     `json:"status"`
	AdminNotes       string     `json:"admin_notes"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	CreatedAt        time.Time  `json:"created_at"`
}

func NewPayoutAccountResponse(a domain.PayoutAccount) PayoutAccountResponse {
	last4 := a.AccountNumber
	if len(last4) > 4 {
		last4 = last4[len(last4)-4:]
	}
	return PayoutAccountResponse{
		ID:                  a.ID.String(),
		BankName:            a.BankName,
		AccountName:         a.AccountName,
		AccountNumberMasked: "****" + last4,
		CreatedAt:           a.CreatedAt,
	}
}

func NewPayoutRequestResponse(r domain.PayoutRequest) PayoutRequestResponse {
	return PayoutRequestResponse{
		ID:               r.ID.String(),
		OrganizerID:      r.OrganizerID.String(),
		OrganizationName: r.OrganizationName,
		PayoutAccountID:  r.PayoutAccountID.String(),
		BankName:         r.BankName,
		AccountLast4:     r.AccountLast4,
		AmountCents:      r.AmountCents,
		Status:           string(r.Status),
		AdminNotes:       r.AdminNotes,
		ReviewedAt:       r.ReviewedAt,
		CreatedAt:        r.CreatedAt,
	}
}

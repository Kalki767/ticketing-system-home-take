package dto

import (
	"time"

	"ticketing/domain"
)

type BalanceResponse struct {
	GrossCents         int64 `json:"gross_cents"`
	OnlineSalesCents   int64 `json:"online_sales_cents"`
	POSSalesCents      int64 `json:"pos_sales_cents"`
	PlatformFeeCents   int64 `json:"platform_fee_cents"`
	NetCents           int64 `json:"net_cents"`
	PaidOutCents       int64 `json:"paid_out_cents"`
	PendingPayoutCents int64 `json:"pending_payout_cents"`
	AvailableCents     int64 `json:"available_cents"`
}

type OrganizerBalanceResponse struct {
	OrganizerID      string `json:"organizer_id"`
	OrganizationName string `json:"organization_name"`
	BalanceResponse
}

type TransactionResponse struct {
	ID               string    `json:"id"`
	Type             string    `json:"type"`
	AmountCents      int64     `json:"amount_cents"`
	BookingReference string    `json:"booking_reference,omitempty"`
	PayoutRequestID  *string   `json:"payout_request_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type SettingsRequest struct {
	FeeBasisPoints int `json:"fee_basis_points" binding:"gte=0,lte=10000"`
}

type SettingsResponse struct {
	FeeBasisPoints int `json:"fee_basis_points"`
}

func NewBalanceResponse(s domain.FinanceSummary) BalanceResponse {
	return BalanceResponse{
		GrossCents:         s.GrossCents,
		OnlineSalesCents:   s.OnlineCents,
		POSSalesCents:      s.POSCents,
		PlatformFeeCents:   s.PlatformFeeCents,
		NetCents:           s.NetCents(),
		PaidOutCents:       s.PaidOutCents,
		PendingPayoutCents: s.PendingPayoutCents,
		AvailableCents:     s.AvailableCents(),
	}
}

func NewOrganizerBalanceResponse(b domain.OrganizerBalance) OrganizerBalanceResponse {
	return OrganizerBalanceResponse{
		OrganizerID:      b.OrganizerID.String(),
		OrganizationName: b.OrganizationName,
		BalanceResponse:  NewBalanceResponse(b.Summary),
	}
}

func NewTransactionResponse(t domain.Transaction) TransactionResponse {
	res := TransactionResponse{
		ID:               t.ID.String(),
		Type:             string(t.Type),
		AmountCents:      t.AmountCents,
		BookingReference: t.BookingReference,
		CreatedAt:        t.CreatedAt,
	}
	if t.PayoutRequestID != nil {
		id := t.PayoutRequestID.String()
		res.PayoutRequestID = &id
	}
	return res
}

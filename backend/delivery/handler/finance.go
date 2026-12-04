package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"ticketing/application/finance"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
)

type FinanceHandler struct {
	service *finance.Service
}

func NewFinanceHandler(service *finance.Service) *FinanceHandler {
	return &FinanceHandler{service: service}
}

func (h *FinanceHandler) Balance(c *gin.Context) {
	summary, err := h.service.Summary(c.Request.Context(), middleware.CurrentPrincipal(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewBalanceResponse(summary))
}

func (h *FinanceHandler) Transactions(c *gin.Context) {
	page, err := h.service.Transactions(c.Request.Context(), middleware.CurrentPrincipal(c), pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewTransactionResponse))
}

func (h *FinanceHandler) OrganizerBalances(c *gin.Context) {
	page, err := h.service.OrganizerBalances(c.Request.Context(), pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewOrganizerBalanceResponse))
}

func (h *FinanceHandler) GetSettings(c *gin.Context) {
	bps, err := h.service.FeeBasisPoints(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.SettingsResponse{FeeBasisPoints: bps})
}

func (h *FinanceHandler) UpdateSettings(c *gin.Context) {
	var req dto.SettingsRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.SetFeeBasisPoints(c.Request.Context(), req.FeeBasisPoints); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.SettingsResponse{FeeBasisPoints: req.FeeBasisPoints})
}

func (h *FinanceHandler) ExportTransactions(c *gin.Context) {
	items, err := h.service.AllTransactions(c.Request.Context(), middleware.CurrentPrincipal(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows := make([][]string, 0, len(items))
	for _, t := range items {
		rows = append(rows, []string{
			t.CreatedAt.UTC().Format(time.RFC3339), string(t.Type), t.BookingReference, formatCents(t.AmountCents),
		})
	}
	writeCSV(c, "transactions.csv", []string{"date", "type", "booking_reference", "amount"}, rows)
}

func (h *FinanceHandler) ExportOrganizerBalances(c *gin.Context) {
	items, err := h.service.AllOrganizerBalances(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	rows := make([][]string, 0, len(items))
	for _, b := range items {
		s := b.Summary
		rows = append(rows, []string{
			safeCell(b.OrganizationName), formatCents(s.OnlineCents), formatCents(s.POSCents), formatCents(s.GrossCents),
			formatCents(s.PlatformFeeCents), formatCents(s.NetCents()), formatCents(s.PaidOutCents),
			formatCents(s.PendingPayoutCents), formatCents(s.AvailableCents()),
		})
	}
	header := []string{"organizer", "online_sales", "pos_sales", "gross", "platform_fees", "net", "paid_out", "pending_payouts", "available"}
	writeCSV(c, "organizer-balances.csv", header, rows)
}

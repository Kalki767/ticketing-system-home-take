package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/payout"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/domain"
	"ticketing/shared"
)

type PayoutHandler struct {
	service *payout.Service
}

func NewPayoutHandler(service *payout.Service) *PayoutHandler {
	return &PayoutHandler{service: service}
}

func (h *PayoutHandler) CreateAccount(c *gin.Context) {
	var req dto.CreatePayoutAccountRequest
	if !bindJSON(c, &req) {
		return
	}
	account, err := h.service.CreateAccount(c.Request.Context(), middleware.CurrentPrincipal(c), payout.AccountInput{
		BankName: req.BankName, AccountName: req.AccountName, AccountNumber: req.AccountNumber,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewPayoutAccountResponse(*account))
}

func (h *PayoutHandler) ListAccounts(c *gin.Context) {
	accounts, err := h.service.ListAccounts(c.Request.Context(), middleware.CurrentPrincipal(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	items := make([]dto.PayoutAccountResponse, 0, len(accounts))
	for _, a := range accounts {
		items = append(items, dto.NewPayoutAccountResponse(a))
	}
	response.OK(c, items)
}

func (h *PayoutHandler) Request(c *gin.Context) {
	var req dto.CreatePayoutRequest
	if !bindJSON(c, &req) {
		return
	}
	created, err := h.service.Request(c.Request.Context(), middleware.CurrentPrincipal(c), req.PayoutAccountID, req.AmountCents)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewPayoutRequestResponse(*created))
}

func (h *PayoutHandler) ListOwn(c *gin.Context) {
	status, ok := payoutStatusFromQuery(c)
	if !ok {
		return
	}
	page, err := h.service.ListOwn(c.Request.Context(), middleware.CurrentPrincipal(c), status, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewPayoutRequestResponse))
}

func (h *PayoutHandler) ListAll(c *gin.Context) {
	status, ok := payoutStatusFromQuery(c)
	if !ok {
		return
	}
	page, err := h.service.ListAll(c.Request.Context(), status, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewPayoutRequestResponse))
}

func (h *PayoutHandler) Approve(c *gin.Context) { h.review(c, h.service.Approve) }
func (h *PayoutHandler) Reject(c *gin.Context)  { h.review(c, h.service.Reject) }

type reviewAction func(ctx context.Context, admin domain.Principal, id uuid.UUID, notes string) (*domain.PayoutRequest, error)

func (h *PayoutHandler) review(c *gin.Context, action reviewAction) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.ReviewPayoutRequest
	if c.Request.ContentLength != 0 && !bindJSON(c, &req) {
		return
	}
	reviewed, err := action(c.Request.Context(), middleware.CurrentPrincipal(c), id, req.Notes)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPayoutRequestResponse(*reviewed))
}

func payoutStatusFromQuery(c *gin.Context) (domain.PayoutStatus, bool) {
	status := domain.PayoutStatus(c.Query("status"))
	switch status {
	case "", domain.PayoutPending, domain.PayoutApproved, domain.PayoutRejected:
		return status, true
	}
	response.Fail(c, shared.Invalid("status must be one of: pending, approved, rejected"))
	return "", false
}

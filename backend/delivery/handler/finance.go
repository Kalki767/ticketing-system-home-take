package handler

import (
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

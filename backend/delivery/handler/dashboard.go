package handler

import (
	"github.com/gin-gonic/gin"

	"ticketing/application/dashboard"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
)

type DashboardHandler struct {
	service *dashboard.Service
}

func NewDashboardHandler(service *dashboard.Service) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) Get(c *gin.Context) {
	d, err := h.service.Get(c.Request.Context(), middleware.CurrentPrincipal(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewDashboardResponse(d))
}

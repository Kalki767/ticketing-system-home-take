package handler

import (
	"github.com/gin-gonic/gin"

	"ticketing/application/auth"
	"ticketing/application/staff"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/domain"
	"ticketing/shared"
)

type StaffHandler struct {
	service *staff.Service
}

func NewStaffHandler(service *staff.Service) *StaffHandler {
	return &StaffHandler{service: service}
}

func (h *StaffHandler) Create(c *gin.Context) {
	var req dto.CreateStaffRequest
	if !bindJSON(c, &req) {
		return
	}
	account, err := h.service.Create(c.Request.Context(), middleware.CurrentPrincipal(c), staff.CreateInput{
		Account: auth.RegisterInput{Email: req.Email, Password: req.Password, FullName: req.FullName},
		Role:    domain.Role(req.Role),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewStaffResponse(*account))
}

func (h *StaffHandler) List(c *gin.Context) {
	role := domain.Role(c.Query("role"))
	if role != "" && role != domain.RolePOS && role != domain.RoleScanner {
		response.Fail(c, shared.Invalid("role must be pos or scanner"))
		return
	}
	page, err := h.service.List(c.Request.Context(), middleware.CurrentPrincipal(c), role, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewStaffResponse))
}

func (h *StaffHandler) SetEvents(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.SetStaffEventsRequest
	if !bindJSON(c, &req) {
		return
	}
	account, err := h.service.SetEvents(c.Request.Context(), middleware.CurrentPrincipal(c), id, req.EventIDs)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewStaffResponse(*account))
}

func (h *StaffHandler) AssignedEvents(c *gin.Context) {
	events, err := h.service.AssignedEvents(c.Request.Context(), middleware.CurrentPrincipal(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	items := make([]dto.EventResponse, 0, len(events))
	for _, e := range events {
		items = append(items, dto.NewEventResponse(e))
	}
	response.OK(c, items)
}

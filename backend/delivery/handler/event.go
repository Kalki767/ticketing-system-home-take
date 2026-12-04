package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ticketing/application/event"
	"ticketing/delivery/dto"
	"ticketing/delivery/middleware"
	"ticketing/delivery/response"
	"ticketing/domain"
	"ticketing/shared"
)

type EventHandler struct {
	service *event.Service
}

func NewEventHandler(service *event.Service) *EventHandler {
	return &EventHandler{service: service}
}

func (h *EventHandler) Create(c *gin.Context) {
	var req dto.CreateEventRequest
	if !bindJSON(c, &req) {
		return
	}
	e, err := h.service.Create(c.Request.Context(), middleware.CurrentPrincipal(c), event.CreateInput{
		Title: req.Title, Description: req.Description, Category: domain.EventCategory(req.Category),
		Venue: req.Venue, ImageURL: req.ImageURL, StartsAt: req.StartsAt, EndsAt: req.EndsAt,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, dto.NewEventResponse(*e))
}

func (h *EventHandler) Get(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	e, err := h.service.Get(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewEventResponse(*e))
}

func (h *EventHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateEventRequest
	if !bindJSON(c, &req) {
		return
	}
	in := event.UpdateInput{
		Title: req.Title, Description: req.Description, Venue: req.Venue,
		ImageURL: req.ImageURL, StartsAt: req.StartsAt, EndsAt: req.EndsAt,
	}
	if req.Category != nil {
		category := domain.EventCategory(*req.Category)
		in.Category = &category
	}
	e, err := h.service.Update(c.Request.Context(), middleware.CurrentPrincipal(c), id, in)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewEventResponse(*e))
}

func (h *EventHandler) Publish(c *gin.Context) { h.transition(c, h.service.Publish) }
func (h *EventHandler) Cancel(c *gin.Context)  { h.transition(c, h.service.Cancel) }

func (h *EventHandler) List(c *gin.Context) {
	h.list(c, func(q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
		return h.service.ListPublished(c.Request.Context(), q, page)
	})
}

func (h *EventHandler) ListOwn(c *gin.Context) {
	h.list(c, func(q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
		return h.service.ListOwn(c.Request.Context(), middleware.CurrentPrincipal(c), q, page)
	})
}

func (h *EventHandler) ListAll(c *gin.Context) {
	h.list(c, func(q domain.EventQuery, page shared.Page) (shared.Paged[domain.Event], error) {
		return h.service.ListAll(c.Request.Context(), q, page)
	})
}

func (h *EventHandler) list(c *gin.Context, fetch func(domain.EventQuery, shared.Page) (shared.Paged[domain.Event], error)) {
	q, err := eventQueryFromRequest(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	page, err := fetch(q, pageFromQuery(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewPageResponse(page, dto.NewEventResponse))
}

func (h *EventHandler) transition(c *gin.Context, action func(ctx context.Context, p domain.Principal, id uuid.UUID) (*domain.Event, error)) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	e, err := action(c.Request.Context(), middleware.CurrentPrincipal(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.NewEventResponse(*e))
}

func eventQueryFromRequest(c *gin.Context) (domain.EventQuery, error) {
	q := domain.EventQuery{
		Search:   c.Query("q"),
		Category: domain.EventCategory(c.Query("category")),
		Status:   domain.EventStatus(c.Query("status")),
	}
	switch q.Category {
	case "", domain.CategoryConcert, domain.CategoryConference, domain.CategoryWorkshop, domain.CategorySports, domain.CategoryOther:
	default:
		return q, shared.Invalid("category must be one of: concert, conference, workshop, sports, other")
	}
	switch q.Status {
	case "", domain.EventDraft, domain.EventPublished, domain.EventCancelled:
	default:
		return q, shared.Invalid("status must be one of: draft, published, cancelled")
	}
	from, err := parseDate(c.Query("from"))
	if err != nil {
		return q, shared.Invalid("from must be a date like 2026-12-31")
	}
	to, err := parseDate(c.Query("to"))
	if err != nil {
		return q, shared.Invalid("to must be a date like 2026-12-31")
	}
	q.From = from
	if to != nil {
		endOfDay := to.AddDate(0, 0, 1)
		q.To = &endOfDay
	}
	return q, nil
}

func parseDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

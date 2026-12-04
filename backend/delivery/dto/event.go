package dto

import (
	"time"

	"ticketing/domain"
)

type CreateEventRequest struct {
	Title       string    `json:"title" binding:"required,max=200"`
	Description string    `json:"description" binding:"max=5000"`
	Category    string    `json:"category" binding:"required,oneof=concert conference workshop sports other"`
	Venue       string    `json:"venue" binding:"required,max=200"`
	ImageURL    string    `json:"image_url" binding:"omitempty,url,max=500"`
	StartsAt    time.Time `json:"starts_at" binding:"required"`
	EndsAt      time.Time `json:"ends_at" binding:"required"`
}

type UpdateEventRequest struct {
	Title       *string    `json:"title" binding:"omitempty,min=1,max=200"`
	Description *string    `json:"description" binding:"omitempty,max=5000"`
	Category    *string    `json:"category" binding:"omitempty,oneof=concert conference workshop sports other"`
	Venue       *string    `json:"venue" binding:"omitempty,min=1,max=200"`
	ImageURL    *string    `json:"image_url" binding:"omitempty,url,max=500"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

type EventResponse struct {
	ID          string    `json:"id"`
	OrganizerID string    `json:"organizer_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Venue       string    `json:"venue"`
	ImageURL    string    `json:"image_url"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Status      string    `json:"status"`
}

func NewEventResponse(e domain.Event) EventResponse {
	return EventResponse{
		ID:          e.ID.String(),
		OrganizerID: e.OrganizerID.String(),
		Title:       e.Title,
		Description: e.Description,
		Category:    string(e.Category),
		Venue:       e.Venue,
		ImageURL:    e.ImageURL,
		StartsAt:    e.StartsAt,
		EndsAt:      e.EndsAt,
		Status:      string(e.Status),
	}
}

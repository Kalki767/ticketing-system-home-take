package dto

import (
	"time"

	"github.com/google/uuid"

	"ticketing/domain"
)

type CreateStaffRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	FullName string `json:"full_name" binding:"required,max=100"`
	Role     string `json:"role" binding:"required,oneof=pos scanner"`
}

type SetStaffEventsRequest struct {
	EventIDs []uuid.UUID `json:"event_ids" binding:"max=100"`
}

type StaffResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Role      string    `json:"role"`
	EventIDs  []string  `json:"event_ids"`
	CreatedAt time.Time `json:"created_at"`
}

func NewStaffResponse(s domain.StaffAccount) StaffResponse {
	ids := make([]string, 0, len(s.EventIDs))
	for _, id := range s.EventIDs {
		ids = append(ids, id.String())
	}
	return StaffResponse{
		ID:        s.User.ID.String(),
		Email:     s.User.Email,
		FullName:  s.User.FullName,
		Role:      string(s.User.Role),
		EventIDs:  ids,
		CreatedAt: s.User.CreatedAt,
	}
}

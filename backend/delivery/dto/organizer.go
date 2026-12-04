package dto

import "ticketing/domain"

type RegisterOrganizerRequest struct {
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=8,max=72"`
	FullName         string `json:"full_name" binding:"required,max=100"`
	OrganizationName string `json:"organization_name" binding:"required,max=150"`
	Phone            string `json:"phone" binding:"max=30"`
}

type UpdateOrganizerProfileRequest struct {
	FullName         string `json:"full_name" binding:"required,max=100"`
	OrganizationName string `json:"organization_name" binding:"required,max=150"`
	Phone            string `json:"phone" binding:"max=30"`
}

type OrganizerResponse struct {
	ID               string `json:"id"`
	Email            string `json:"email"`
	FullName         string `json:"full_name"`
	Status           string `json:"status"`
	OrganizationName string `json:"organization_name"`
	Phone            string `json:"phone"`
}

func NewOrganizerResponse(o domain.Organizer) OrganizerResponse {
	return OrganizerResponse{
		ID:               o.User.ID.String(),
		Email:            o.User.Email,
		FullName:         o.User.FullName,
		Status:           string(o.User.Status),
		OrganizationName: o.Profile.OrganizationName,
		Phone:            o.Profile.Phone,
	}
}

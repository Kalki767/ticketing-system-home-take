package domain

import "github.com/google/uuid"

type Principal struct {
	UserID uuid.UUID
	Role   Role
}

package models

import (
	"time"
	"uuid"
)

type UserRequest struct {
	Username string `json:"username"`
}

type UserResponse struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

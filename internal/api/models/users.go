package models

import (
	"regexp"
	"time"
	"uuid"
)

type UserRequest struct {
	Username string `json:"username" validate:"required,min=2,max=100" validate_error:"username must be 2 to 100 lowercase letters or underscores, and start and end with a letter"`
}

var usernamePattern = regexp.MustCompile(`^[a-z][a-z_]*[a-z]$`)

// Validate checks the username constraints. It implements Validator.
func (r UserRequest) Validate() error {
	if err := validateStruct(r); err != nil {
		return err
	}
	if !usernamePattern.MatchString(r.Username) {
		return FieldErrors{
			{
				Pointer: "#/username",
				Detail:  "username must be 2 to 100 lowercase letters or underscores, and start and end with a letter",
			},
		}
	}

	return nil
}

// compile-time check that UserRequest satisfies Validator.
var _ Validator = UserRequest{}

type UserResponse struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

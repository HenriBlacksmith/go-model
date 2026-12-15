package ports

import (
	"context"
	"uuid"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (models.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (models.User, error)
	ListUsers(ctx context.Context, page, pageSize int) ([]models.User, int64, error)
	UpdateUser(ctx context.Context, id uuid.UUID, name string) (models.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

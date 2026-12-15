package users

import (
	"context"
	"errors"
	"uuid"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

var (
	ErrUserNotFound         = errors.New("user not found")
	ErrUsernameAlreadyInUse = errors.New("username already in use")
)

type Service struct {
	repository ports.UserRepository
}

func NewService(repository ports.UserRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, username string) (models.User, error) {
	return s.repository.CreateUser(ctx, models.User{
		ID:   uuid.New(),
		Name: username,
	})
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (models.User, error) {
	return s.repository.GetUser(ctx, id)
}

func (s *Service) List(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	return s.repository.ListUsers(ctx, page, pageSize)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, username string) (models.User, error) {
	return s.repository.UpdateUser(ctx, id, username)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteUser(ctx, id)
}

package database

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
	"github.com/HenriBlacksmith/go-model/internal/core/users"
	"gorm.io/gorm"
)

type userRecord struct {
	ID        string `gorm:"type:uuid;primaryKey"`
	Name      string `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (userRecord) TableName() string {
	return "users"
}

type UserRepository struct {
	db  *gorm.DB
	dsn string
}

func NewUserRepository(db *gorm.DB, dsn string) *UserRepository {
	return &UserRepository{db: db, dsn: dsn}
}

var (
	_ ports.UserRepository  = (*UserRepository)(nil)
	_ ports.HealthChecker   = (*UserRepository)(nil)
	_ ports.UserEventSource = (*UserRepository)(nil)
)

func (r *UserRepository) CheckHealth(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("get database connection pool: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	return nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user models.User) (models.User, error) {
	record := userRecord{ID: user.ID.String(), Name: user.Name}
	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return models.User{}, translateError(err)
	}

	return toCoreUser(record)
}

func (r *UserRepository) GetUser(ctx context.Context, id uuid.UUID) (models.User, error) {
	var record userRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id.String()).Error; err != nil {
		return models.User{}, translateError(err)
	}

	return toCoreUser(record)
}

func (r *UserRepository) ListUsers(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&userRecord{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	var records []userRecord
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Order("name ASC").Order("id ASC").Limit(pageSize).Offset(offset).Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	result := make([]models.User, len(records))
	for i, record := range records {
		user, err := toCoreUser(record)
		if err != nil {
			return nil, 0, err
		}
		result[i] = user
	}

	return result, total, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, id uuid.UUID, name string) (models.User, error) {
	result := r.db.WithContext(ctx).Model(&userRecord{}).Where("id = ?", id.String()).Update("name", name)
	if result.Error != nil {
		return models.User{}, translateError(result.Error)
	}
	if result.RowsAffected == 0 {
		return models.User{}, users.ErrUserNotFound
	}
	var record userRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id.String()).Error; err != nil {
		return models.User{}, translateError(err)
	}

	return toCoreUser(record)
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&userRecord{}, "id = ?", id.String())
	if result.Error != nil {
		return translateError(result.Error)
	}
	if result.RowsAffected == 0 {
		return users.ErrUserNotFound
	}

	return nil
}

func toCoreUser(record userRecord) (models.User, error) {
	id, err := uuid.Parse(record.ID)
	if err != nil {
		return models.User{}, fmt.Errorf("parse stored user UUID: %w", err)
	}

	return models.User{
		ID:        id,
		Name:      record.Name,
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}, nil
}

func translateError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return users.ErrUserNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return users.ErrUsernameAlreadyInUse
	default:
		return err
	}
}

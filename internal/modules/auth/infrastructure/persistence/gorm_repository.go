package persistence

import (
	"context"
	"errors"

	"gia-starter-app-V1/internal/modules/auth/domain"
	"gia-starter-app-V1/internal/modules/auth/ports"

	"gorm.io/gorm"
)

type GormAuthRepository struct {
	db *gorm.DB
}

func NewGormAuthRepository(db *gorm.DB) ports.AuthRepository {
	return &GormAuthRepository{db: db}
}

func (r *GormAuthRepository) FindByEmail(ctx context.Context, email string) (*domain.AuthAccount, error) {
	var model AccountModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return ToDomain(&model), nil
}

func (r *GormAuthRepository) FindByID(ctx context.Context, userID uint) (*domain.AuthAccount, error) {
	var model AccountModel
	if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return ToDomain(&model), nil
}

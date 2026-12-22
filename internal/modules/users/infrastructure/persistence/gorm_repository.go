package persistence

import (
	"context"
	"errors"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/ports"

	"gorm.io/gorm"
)

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) ports.UserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) CreateUser(ctx context.Context, user domain.User) error {
	return r.db.WithContext(ctx).Create(ToPersistence(user)).Error
}

func (r *GormUserRepository) FindByEmailUser(ctx context.Context, email string) (*domain.User, error) {
	var model UserModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, err
	}
	return ToDomain(&model), nil
}

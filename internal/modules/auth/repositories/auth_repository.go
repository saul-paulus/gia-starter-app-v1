package repositories

import (
	"gia-starter-app-V1/internal/modules/auth/domain"

	"gorm.io/gorm"
)

type AuthRepository interface {
	FindByEmail(email string) (*domain.AuthUser, error)
}

type AuthRepositoryImpl struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &AuthRepositoryImpl{db: db}
}

func (r *AuthRepositoryImpl) FindByEmail(email string) (*domain.AuthUser, error) {
	var user domain.AuthUser
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

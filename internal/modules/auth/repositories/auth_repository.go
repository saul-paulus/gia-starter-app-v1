package repositories

import (
	"gia-starter-app-V1/internal/modules/auth/infrastructure/persistence"
	"gia-starter-app-V1/internal/modules/auth/ports"

	"gorm.io/gorm"
)

// AuthRepository is kept for backwards compatibility; new code should depend on ports.AuthRepository.
type AuthRepository = ports.AuthRepository

func NewAuthRepository(db *gorm.DB) ports.AuthRepository {
	return persistence.NewGormAuthRepository(db)
}

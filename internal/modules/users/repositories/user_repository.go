package repositories

import (
	"gia-starter-app-V1/internal/modules/users/infrastructure/persistence"
	"gia-starter-app-V1/internal/modules/users/ports"

	"gorm.io/gorm"
)

// UsersRepository is kept for backwards compatibility; new code should depend on ports.UserRepository.
type UsersRepository = ports.UserRepository

func NewUsersRepository(db *gorm.DB) ports.UserRepository {
	return persistence.NewGormUserRepository(db)
}

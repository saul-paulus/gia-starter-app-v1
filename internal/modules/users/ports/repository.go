package ports

import (
	"context"
	"errors"

	"gia-starter-app-V1/internal/modules/users/domain"
)

// ErrNotFound is the persistence-agnostic sentinel returned when a user does not exist.
// Infrastructure adapters map their driver-specific not-found errors to this sentinel.
var ErrNotFound = errors.New("user not found")

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) error
	FindByEmailUser(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uint) (*domain.User, error)
	FindAll(ctx context.Context) ([]domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) error
	DeleteUser(ctx context.Context, id uint) error
}

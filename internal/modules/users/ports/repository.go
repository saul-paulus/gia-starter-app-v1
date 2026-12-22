package ports

import (
	"context"

	"gia-starter-app-V1/internal/modules/users/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) error
	FindByEmailUser(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uint) (*domain.User, error)
	FindAll(ctx context.Context) ([]domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) error
	DeleteUser(ctx context.Context, id uint) error
}

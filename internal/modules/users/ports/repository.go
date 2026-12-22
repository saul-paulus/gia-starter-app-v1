package ports

import (
	"context"

	"gia-starter-app-V1/internal/modules/users/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) error
	FindByEmailUser(ctx context.Context, email string) (*domain.User, error)
}

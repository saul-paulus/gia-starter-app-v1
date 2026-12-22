package ports

import (
	"context"

	"gia-starter-app-V1/internal/modules/auth/domain"
)

type AuthRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.AuthAccount, error)
	FindByID(ctx context.Context, userID uint) (*domain.AuthAccount, error)
}

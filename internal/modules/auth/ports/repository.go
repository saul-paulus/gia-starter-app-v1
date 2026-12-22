package ports

import (
	"context"
	"errors"

	"gia-starter-app-V1/internal/modules/auth/domain"
)

// ErrNotFound is the persistence-agnostic sentinel returned when an account does not exist.
// Infrastructure adapters map their driver-specific not-found errors to this sentinel.
var ErrNotFound = errors.New("account not found")

type AuthRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.AuthAccount, error)
	FindByID(ctx context.Context, userID uint) (*domain.AuthAccount, error)
}

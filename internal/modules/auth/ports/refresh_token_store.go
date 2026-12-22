package ports

import (
	"context"
	"time"

	"gia-starter-app-V1/internal/modules/auth/domain"
)

type RefreshTokenStore interface {
	Save(ctx context.Context, tokenHash string, userID uint, expiresAt time.Time) error
	FindByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	// Rotate atomically revokes the old token and stores the replacement.
	Rotate(ctx context.Context, oldHash, newHash string, userID uint, newExpiresAt, now time.Time) error
	Revoke(ctx context.Context, tokenHash string, now time.Time) error
}

package ports

import (
	"context"
	"time"
)

// AccessTokenIdentity holds the verified identity extracted from an access token.
type AccessTokenIdentity struct {
	JTI       string
	UserID    uint
	RoleID    int
	ExpiresAt time.Time
}

type AccessTokenParser interface {
	Parse(ctx context.Context, token string) (*AccessTokenIdentity, error)
}

type AccessTokenRevocationStore interface {
	Revoke(ctx context.Context, jti string, userID uint, expiresAt time.Time, now time.Time) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

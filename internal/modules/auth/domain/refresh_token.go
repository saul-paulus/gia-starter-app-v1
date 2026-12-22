package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

var ErrRefreshTokenInvalid = errors.New("refresh token is invalid, expired, or revoked")

// RefreshToken is the persisted record of an issued refresh token.
// Only the SHA-256 hash of the raw token is stored.
type RefreshToken struct {
	ID        uint
	UserID    uint
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

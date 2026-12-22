package security

import (
	"context"
	"testing"
	"time"

	"gia-starter-app-V1/internal/modules/auth/ports"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	"gia-starter-app-V1/internal/shared/constant"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

func TestJWTIssuer(t *testing.T) {
	const secret = "test-secret-with-at-least-32-bytes"
	now := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	issuer := NewJWTIssuer(secret, time.Hour, fixedClock(now))

	token, expiresIn, err := issuer.IssueAccessToken(context.Background(), ports.AccessTokenClaims{
		UserID: 42,
		RoleID: constant.RoleAdmin,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3600), expiresIn)

	claims := &sharedAuth.Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithIssuer(sharedAuth.TokenIssuer), jwt.WithAudience(sharedAuth.TokenAudience),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(func() time.Time { return now }))
	require.NoError(t, err)
	assert.True(t, parsed.Valid)
	assert.Equal(t, "42", claims.Subject)
	assert.Equal(t, constant.RoleAdmin, claims.Role)
	assert.NotEmpty(t, claims.ID, "access tokens must include a jti for revocation")
	assert.Equal(t, now.Add(time.Hour).Unix(), claims.ExpiresAt.Unix())
}

func TestJWTIssuerRejectsInvalidConfig(t *testing.T) {
	issuer := NewJWTIssuer("short", time.Hour, fixedClock(time.Now()))
	_, _, err := issuer.IssueAccessToken(context.Background(), ports.AccessTokenClaims{UserID: 1, RoleID: constant.RoleAdmin})
	assert.Error(t, err)
}

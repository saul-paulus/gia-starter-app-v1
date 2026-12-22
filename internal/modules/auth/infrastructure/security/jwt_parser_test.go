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

func TestJWTParser(t *testing.T) {
	const secret = "test-secret-with-at-least-32-bytes"
	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	issuer := NewJWTIssuer(secret, time.Hour, fixedClock(now))
	parser := NewJWTParser(secret, fixedClock(now))

	token, _, err := issuer.IssueAccessToken(context.Background(), ports.AccessTokenClaims{UserID: 42, RoleID: constant.RoleAdmin})
	require.NoError(t, err)

	identity, err := parser.Parse(context.Background(), token)
	require.NoError(t, err)
	assert.NotEmpty(t, identity.JTI)
	assert.Equal(t, uint(42), identity.UserID)
	assert.Equal(t, constant.RoleAdmin, identity.RoleID)
	assert.Equal(t, now.Add(time.Hour).Unix(), identity.ExpiresAt.Unix())

	_, err = parser.Parse(context.Background(), "")
	assert.Error(t, err)
}

func TestJWTParserRejectsTokenWithoutJTI(t *testing.T) {
	const secret = "test-secret-with-at-least-32-bytes"
	now := time.Now()
	claims := sharedAuth.Claims{
		Role: constant.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    sharedAuth.TokenIssuer,
			Audience:  jwt.ClaimStrings{sharedAuth.TokenAudience},
			Subject:   "42",
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)

	_, err = NewJWTParser(secret, fixedClock(now)).Parse(context.Background(), token)
	assert.Error(t, err)
}

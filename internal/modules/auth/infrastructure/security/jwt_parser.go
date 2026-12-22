package security

import (
	"context"
	"strconv"
	"time"

	"gia-starter-app-V1/internal/modules/auth/ports"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/golang-jwt/jwt/v5"
)

type JWTParser struct {
	secret string
	clock  ports.Clock
}

func NewJWTParser(secret string, clock ports.Clock) *JWTParser {
	return &JWTParser{secret: secret, clock: clock}
}

func (p *JWTParser) Parse(_ context.Context, rawToken string) (*ports.AccessTokenIdentity, error) {
	if len(p.secret) < 32 || rawToken == "" {
		return nil, appErrors.ErrUnauthorized
	}

	now := time.Now
	if p.clock != nil {
		now = p.clock.Now
	}

	claims := &sharedAuth.Claims{}
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(*jwt.Token) (any, error) { return []byte(p.secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(sharedAuth.TokenIssuer),
		jwt.WithAudience(sharedAuth.TokenAudience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(now),
	)
	if err != nil || token == nil || !token.Valid || claims.ID == "" || claims.ExpiresAt == nil {
		return nil, appErrors.ErrUnauthorized
	}

	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || userID == 0 || claims.Role == 0 {
		return nil, appErrors.ErrUnauthorized
	}

	return &ports.AccessTokenIdentity{
		JTI:       claims.ID,
		UserID:    uint(userID),
		RoleID:    claims.Role,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

var _ ports.AccessTokenParser = (*JWTParser)(nil)

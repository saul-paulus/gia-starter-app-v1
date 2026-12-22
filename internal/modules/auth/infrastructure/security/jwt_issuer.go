package security

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"time"

	"gia-starter-app-V1/internal/modules/auth/ports"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/golang-jwt/jwt/v5"
)

type JWTIssuer struct {
	secret   string
	tokenTTL time.Duration
	clock    ports.Clock
}

func NewJWTIssuer(secret string, tokenTTL time.Duration, clock ports.Clock) *JWTIssuer {
	return &JWTIssuer{secret: secret, tokenTTL: tokenTTL, clock: clock}
}

func (i *JWTIssuer) IssueAccessToken(_ context.Context, claims ports.AccessTokenClaims) (string, int64, error) {
	if len(i.secret) < 32 || i.tokenTTL <= 0 || claims.UserID == 0 || claims.RoleID == 0 {
		return "", 0, appErrors.ErrInternal
	}
	if i.clock == nil {
		return "", 0, appErrors.ErrInternal
	}

	jti, err := randomHex(16)
	if err != nil {
		return "", 0, appErrors.ErrInternal
	}

	now := i.clock.Now()
	expiresAt := now.Add(i.tokenTTL)
	jwtClaims := sharedAuth.Claims{
		Role: claims.RoleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    sharedAuth.TokenIssuer,
			Audience:  jwt.ClaimStrings{sharedAuth.TokenAudience},
			Subject:   strconv.FormatUint(uint64(claims.UserID), 10),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims).SignedString([]byte(i.secret))
	if err != nil {
		return "", 0, appErrors.ErrInternal
	}
	return token, int64(i.tokenTTL.Seconds()), nil
}

func randomHex(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

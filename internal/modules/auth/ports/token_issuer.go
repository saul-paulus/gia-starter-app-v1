package ports

import (
	"context"
)

type AccessTokenClaims struct {
	UserID uint
	RoleID int
}

type TokenIssuer interface {
	IssueAccessToken(ctx context.Context, claims AccessTokenClaims) (token string, expiresIn int64, err error)
}

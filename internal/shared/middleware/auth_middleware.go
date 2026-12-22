package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/httpx"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserAuthorizer interface {
	Authorize(ctx context.Context, userID uint, allowedRoles ...int) (int, error)
}

// AccessTokenRevocationChecker denies access tokens that have been revoked on logout.
type AccessTokenRevocationChecker interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

func Authenticate(secret string, revocations AccessTokenRevocationChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httpx.WriteError(c, appErrors.ErrUnauthorized)
			c.Abort()
			return
		}

		claims := &sharedAuth.Claims{}
		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (any, error) {
				return []byte(secret), nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(sharedAuth.TokenIssuer),
			jwt.WithAudience(sharedAuth.TokenAudience),
			jwt.WithExpirationRequired(),
		)
		if err != nil || token == nil || !token.Valid {
			httpx.WriteError(c, appErrors.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token"))
			c.Abort()
			return
		}

		userID, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || userID == 0 || claims.Role == 0 || (revocations != nil && claims.ID == "") {
			httpx.WriteError(c, appErrors.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid token claims"))
			c.Abort()
			return
		}

		if revocations != nil {
			revoked, err := revocations.IsRevoked(c.Request.Context(), claims.ID)
			if err != nil {
				httpx.WriteError(c, appErrors.ErrInternal)
				c.Abort()
				return
			}
			if revoked {
				httpx.WriteError(c, appErrors.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "token has been revoked"))
				c.Abort()
				return
			}
		}

		c.Set(sharedAuth.UserIDContextKey, uint(userID))
		c.Set(sharedAuth.UserRoleContextKey, claims.Role)
		c.Set(sharedAuth.TokenIDContextKey, claims.ID)
		c.Next()
	}
}

// RequireRoles verifies the user's current status and role via an authorizer port.
// This prevents a valid token from retaining access after deactivation or a role change.
func RequireRoles(authorizer UserAuthorizer, roles ...int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDValue, exists := c.Get(sharedAuth.UserIDContextKey)
		userID, ok := userIDValue.(uint)
		if !exists || !ok || userID == 0 {
			httpx.WriteError(c, appErrors.ErrUnauthorized)
			c.Abort()
			return
		}

		roleID, err := authorizer.Authorize(c.Request.Context(), userID, roles...)
		if err != nil {
			if appErr, ok := err.(*appErrors.AppError); ok {
				httpx.WriteError(c, appErr)
			} else {
				httpx.WriteError(c, appErrors.ErrInternal)
			}
			c.Abort()
			return
		}

		c.Set(sharedAuth.UserRoleContextKey, roleID)
		c.Next()
	}
}

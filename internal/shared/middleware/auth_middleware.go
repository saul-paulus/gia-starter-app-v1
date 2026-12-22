package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserAuthorizer interface {
	Authorize(ctx context.Context, userID uint, allowedRoles ...int) (int, error)
}

func Authenticate(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			abortWithAuthError(c, appErrors.ErrUnauthorized)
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
			abortWithAuthError(c, appErrors.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token"))
			return
		}

		userID, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil || userID == 0 || claims.Role == 0 {
			abortWithAuthError(c, appErrors.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid token claims"))
			return
		}

		c.Set(sharedAuth.UserIDContextKey, uint(userID))
		c.Set(sharedAuth.UserRoleContextKey, claims.Role)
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
			abortWithAuthError(c, appErrors.ErrUnauthorized)
			return
		}

		roleID, err := authorizer.Authorize(c.Request.Context(), userID, roles...)
		if err != nil {
			if appErr, ok := err.(*appErrors.AppError); ok {
				abortWithAuthError(c, appErr)
				return
			}
			abortWithAuthError(c, appErrors.ErrInternal)
			return
		}

		c.Set(sharedAuth.UserRoleContextKey, roleID)
		c.Next()
	}
}

func abortWithAuthError(c *gin.Context, err *appErrors.AppError) {
	c.AbortWithStatusJSON(err.Status, response.ApiErrorResponse(err))
}

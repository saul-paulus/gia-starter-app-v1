package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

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

// RequireRoles verifies the user's current status and role in the database.
// This prevents a valid token from retaining access after deactivation or a role change.
func RequireRoles(db *gorm.DB, roles ...int) gin.HandlerFunc {
	allowedRoles := make(map[int]struct{}, len(roles))
	for _, role := range roles {
		allowedRoles[role] = struct{}{}
	}

	return func(c *gin.Context) {
		userIDValue, exists := c.Get(sharedAuth.UserIDContextKey)
		userID, ok := userIDValue.(uint)
		if !exists || !ok || userID == 0 {
			abortWithAuthError(c, appErrors.ErrUnauthorized)
			return
		}

		var user struct {
			RoleID   int  `gorm:"column:id_role"`
			IsActive bool `gorm:"column:is_active"`
		}
		err := db.WithContext(c.Request.Context()).
			Table("users").
			Select("id_role", "is_active").
			Where("id = ?", userID).
			Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			abortWithAuthError(c, appErrors.ErrUnauthorized)
			return
		}
		if err != nil {
			abortWithAuthError(c, appErrors.ErrInternal)
			return
		}
		if !user.IsActive {
			abortWithAuthError(c, appErrors.ErrForbidden)
			return
		}

		c.Set(sharedAuth.UserRoleContextKey, user.RoleID)
		if _, allowed := allowedRoles[user.RoleID]; !allowed {
			abortWithAuthError(c, appErrors.ErrForbidden)
			return
		}

		c.Next()
	}
}

func abortWithAuthError(c *gin.Context, err *appErrors.AppError) {
	c.AbortWithStatusJSON(err.Status, response.ApiErrorResponse(err))
}

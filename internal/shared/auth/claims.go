package auth

import "github.com/golang-jwt/jwt/v5"

const (
	TokenIssuer   = "gia-starter-app"
	TokenAudience = "gia-starter-app-api"

	UserIDContextKey   = "auth_user_id"
	UserRoleContextKey = "auth_user_role"
	TokenIDContextKey  = "auth_token_id"
)

type Claims struct {
	Role int `json:"role"`
	jwt.RegisteredClaims
}

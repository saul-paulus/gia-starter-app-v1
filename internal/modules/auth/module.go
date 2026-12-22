package auth

import (
	"time"

	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/modules/auth/http"
	"gia-starter-app-V1/internal/modules/auth/infrastructure/persistence"
	"gia-starter-app-V1/internal/modules/auth/infrastructure/security"
	"gia-starter-app-V1/internal/modules/auth/repositories"
	"gia-starter-app-V1/internal/modules/auth/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	handler *http.AuthHandler
}

func NewModule(db *gorm.DB, cfg *config.AuthConfig) *Module {
	clock := security.SystemClock{}
	refreshTTL := time.Duration(cfg.RefreshTokenTTLMinutes) * time.Minute

	service := services.NewAuthService(services.Dependencies{
		Repository:            repositories.NewAuthRepository(db),
		TokenIssuer:           security.NewJWTIssuer(cfg.JWTSecret, time.Duration(cfg.TokenTTLMinutes)*time.Minute, clock),
		TokenParser:           security.NewJWTParser(cfg.JWTSecret, clock),
		PasswordVerifier:      security.NewBcryptVerifier(),
		RefreshTokens:         persistence.NewGormRefreshTokenStore(db),
		RefreshTokenGenerator: security.NewRandomRefreshTokenGenerator(refreshTTL, clock),
		AccessTokenRevocation: persistence.NewGormAccessTokenRevocationStore(db),
		Clock:                 clock,
	})

	return &Module{handler: http.NewAuthHandler(service)}
}

func (m *Module) Register(r *gin.RouterGroup, authenticate gin.HandlerFunc, loginRateLimit gin.HandlerFunc) {
	group := r.Group("/auth")
	group.POST("/login", loginRateLimit, m.handler.Login)
	group.POST("/refresh", loginRateLimit, m.handler.Refresh)
	group.POST("/logout", authenticate, m.handler.Logout)
}

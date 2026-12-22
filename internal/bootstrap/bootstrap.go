package bootstrap

import (
	"fmt"
	"strings"

	"gia-starter-app-V1/internal/delivery/http"
	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/infrastructure/database"
	"gia-starter-app-V1/internal/infrastructure/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func InitApp() {
	logger.InitLogger()
	logger.Info("Starting GIA Starter App...")

	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}
	if cfg.App.Port < 1 || cfg.App.Port > 65535 {
		logger.Fatal("Invalid application port")
	}
	if len(strings.TrimSpace(cfg.Auth.JWTSecret)) < 32 || cfg.Auth.TokenTTLMinutes <= 0 {
		logger.Fatal("Invalid auth configuration: JWT_SECRET must contain at least 32 bytes and JWT_TTL_MINUTES must be positive")
	}
	if cfg.Auth.RefreshTokenTTLMinutes <= 0 {
		logger.Fatal("Invalid auth configuration: REFRESH_TOKEN_TTL_MINUTES must be positive")
	}
	if cfg.Auth.LoginRateLimit <= 0 || cfg.Auth.LoginRateWindowSeconds <= 0 {
		logger.Fatal("Invalid auth configuration: LOGIN_RATE_LIMIT and LOGIN_RATE_WINDOW_SECONDS must be positive")
	}

	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Database connection failed", zap.Error(err))
	}

	router := gin.Default()
	http.SetupRouter(router, db, cfg)

	address := fmt.Sprintf(":%d", cfg.App.Port)
	if err := router.Run(address); err != nil {
		logger.Fatal("HTTP server stopped", zap.Error(err))
	}
}

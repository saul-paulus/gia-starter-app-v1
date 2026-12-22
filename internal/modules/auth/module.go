package auth

import (
	"time"

	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/modules/auth/http"
	"gia-starter-app-V1/internal/modules/auth/repositories"
	"gia-starter-app-V1/internal/modules/auth/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	handler *http.AuthHandler
}

func NewModule(db *gorm.DB, cfg *config.AuthConfig) *Module {
	repo := repositories.NewAuthRepository(db)
	service := services.NewAuthService(repo, cfg.JWTSecret, time.Duration(cfg.TokenTTLMinutes)*time.Minute)
	handler := http.NewAuthHandler(service)

	return &Module{handler: handler}
}

func (m *Module) Register(r *gin.RouterGroup) {
	group := r.Group("/auth")
	group.POST("/login", m.handler.Login)
}

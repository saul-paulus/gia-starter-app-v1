package http

import (
	"net/http"
	"strings"
	"time"

	_ "gia-starter-app-V1/docs"
	"gia-starter-app-V1/internal/infrastructure/authorization"
	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/infrastructure/ratelimit"
	"gia-starter-app-V1/internal/modules/auth"
	"gia-starter-app-V1/internal/modules/auth/infrastructure/persistence"
	"gia-starter-app-V1/internal/modules/users"
	"gia-starter-app-V1/internal/shared/constant"
	"gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/middleware"
	"gia-starter-app-V1/internal/shared/response"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter configures all routes, middleware, and special handlers for the application.
func SetupRouter(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	r.HandleMethodNotAllowed = true

	r.NoRoute(func(c *gin.Context) {
		res := response.ApiErrorResponse(errors.ErrNotFound)
		c.JSON(http.StatusNotFound, res)
	})

	r.NoMethod(func(c *gin.Context) {
		res := response.ApiErrorResponse(errors.ErrBadRequest)
		c.JSON(http.StatusMethodNotAllowed, res)
	})

	r.Use(middleware.ErrorHandler())

	revocations := persistence.NewGormAccessTokenRevocationStore(db)
	authorizer := authorization.NewGormUserAuthorizer(db)
	authenticate := middleware.Authenticate(cfg.Auth.JWTSecret, revocations)
	adminOnly := middleware.RequireRoles(authorizer, constant.RoleAdmin)
	loginRateLimit := middleware.RateLimit(ratelimit.NewMemoryLimiter(
		cfg.Auth.LoginRateLimit,
		time.Duration(cfg.Auth.LoginRateWindowSeconds)*time.Second,
	))

	// Swagger UI is public only outside production; in production it requires an admin token.
	// Set SWAGGER_ENABLED=false to remove the routes completely.
	if cfg.App.SwaggerEnabled {
		swaggerHandler := ginSwagger.WrapHandler(swaggerFiles.Handler)
		if strings.EqualFold(strings.TrimSpace(cfg.App.Env), "production") {
			r.GET("/swagger/*any", authenticate, adminOnly, swaggerHandler)
		} else {
			r.GET("/swagger/*any", swaggerHandler)
		}
	}

	usersModule := users.NewModule(db)
	authModule := auth.NewModule(db, &cfg.Auth)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthCheck)

		authModule.Register(v1, authenticate, loginRateLimit)
		usersModule.Register(v1, authenticate, adminOnly)
	}
}

// HealthCheck godoc
// @Summary      Health check
// @Description  Memeriksa apakah aplikasi sedang berjalan dengan normal
// @Tags         System
// @Produce      json
// @Success      200  {object}  response.Response
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	res := response.ApiSuccessResponse(http.StatusOK, "Health check OK", gin.H{
		"status": "UP OK",
	})
	c.JSON(http.StatusOK, res)
}

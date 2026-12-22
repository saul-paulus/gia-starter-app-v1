package http

import (
	"net/http"

	_ "gia-starter-app-V1/docs"
	"gia-starter-app-V1/internal/infrastructure/authorization"
	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/modules/auth"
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
func SetupRouter(r *gin.Engine, db *gorm.DB, authConfig *config.AuthConfig) {
	r.HandleMethodNotAllowed = true

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.NoRoute(func(c *gin.Context) {
		res := response.ApiErrorResponse(errors.ErrNotFound)
		c.JSON(http.StatusNotFound, res)
	})

	r.NoMethod(func(c *gin.Context) {
		res := response.ApiErrorResponse(errors.ErrBadRequest)
		c.JSON(http.StatusMethodNotAllowed, res)
	})

	r.Use(middleware.ErrorHandler())

	usersModule := users.NewModule(db)
	authModule := auth.NewModule(db, authConfig)
	authorizer := authorization.NewGormUserAuthorizer(db)
	authenticate := middleware.Authenticate(authConfig.JWTSecret)
	adminOnly := middleware.RequireRoles(authorizer, constant.RoleAdmin)

	v1 := r.Group("/api/v1")
	{
		// @Summary      Health check
		// @Description  Memeriksa apakah aplikasi sedang berjalan dengan normal
		// @Tags         System
		// @Produce      json
		// @Success      200  {object}  response.Response
		// @Router       /health [get]
		v1.GET("/health", func(c *gin.Context) {
			res := response.ApiSuccessResponse(http.StatusOK, "Health check OK", gin.H{
				"status": "UP OK",
			})
			c.JSON(http.StatusOK, res)
		})

		authModule.Register(v1)
		usersModule.Register(v1, authenticate, adminOnly)
	}
}

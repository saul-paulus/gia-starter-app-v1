package users

import (
	"gia-starter-app-V1/internal/modules/users/http"
	"gia-starter-app-V1/internal/modules/users/infrastructure/security"
	"gia-starter-app-V1/internal/modules/users/repositories"
	"gia-starter-app-V1/internal/modules/users/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	handler *http.UsersHandler
}

func NewModule(db *gorm.DB) *Module {
	repo := repositories.NewUsersRepository(db)
	hasher := security.NewBcryptHasher()
	svc := services.NewUsersService(repo, hasher)
	handler := http.NewUsersHandler(svc)

	return &Module{handler: handler}
}

func (m *Module) Register(r *gin.RouterGroup, authenticate, adminOnly gin.HandlerFunc) {
	// Public registration creates a regular (non-admin) user.
	public := r.Group("/users")
	public.POST("", m.handler.CreateUserHandler)

	// User management requires a valid admin token.
	admin := r.Group("/users", authenticate, adminOnly)
	admin.GET("", m.handler.Index)
	admin.GET("/:id", m.handler.GetUserHandler)
	admin.PUT("/:id", m.handler.UpdateUserHandler)
	admin.DELETE("/:id", m.handler.DeleteUserHandler)
}

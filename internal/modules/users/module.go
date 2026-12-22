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
	group := r.Group("/users")

	group.POST("", m.handler.CreateUserHandler)
	group.GET("", authenticate, adminOnly, m.handler.Index)
}

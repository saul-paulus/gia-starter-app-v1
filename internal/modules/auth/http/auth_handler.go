package http

import (
	"net/http"

	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/services"
	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/httpx"
	"gia-starter-app-V1/internal/shared/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login godoc
// @Summary      Login
// @Description  Authenticates an active user and returns a JWT access token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest  true  "Login request payload"
// @Success      200      {object}  response.Response{data=dto.LoginResponse}
// @Failure      400      {object}  response.Response{error=map[string]string}
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      500      {object}  response.Response{error=map[string]string}
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid login request"))
		return
	}

	loginResponse, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "Login successful", loginResponse))
}

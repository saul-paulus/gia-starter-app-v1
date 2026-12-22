package http

import (
	"errors"
	"io"
	"net/http"
	"strings"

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
// @Description  Authenticates an active user and returns an access token and a refresh token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest  true  "Login request payload"
// @Success      200      {object}  response.Response{data=dto.LoginResponse}
// @Failure      400      {object}  response.Response{error=map[string]string}
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      429      {object}  response.Response{error=map[string]string}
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

// Refresh godoc
// @Summary      Refresh access token
// @Description  Rotates the refresh token and issues a new access token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.RefreshRequest  true  "Refresh token payload"
// @Success      200      {object}  response.Response{data=dto.LoginResponse}
// @Failure      400      {object}  response.Response{error=map[string]string}
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      429      {object}  response.Response{error=map[string]string}
// @Failure      500      {object}  response.Response{error=map[string]string}
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid refresh request"))
		return
	}

	loginResponse, err := h.authService.Refresh(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "Token refreshed", loginResponse))
}

// Logout godoc
// @Summary      Logout
// @Description  Revokes the current access token and optionally the provided refresh token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.LogoutRequest  false  "Optional refresh token to revoke"
// @Success      200      {object}  response.Response
// @Failure      400      {object}  response.Response{error=map[string]string}
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      500      {object}  response.Response{error=map[string]string}
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if c.Request.Body != nil {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			httpx.WriteError(c, appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid logout request"))
			return
		}
	}

	parts := strings.Fields(c.GetHeader("Authorization"))
	if len(parts) != 2 {
		httpx.WriteError(c, appErrors.ErrUnauthorized)
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req, parts[1]); err != nil {
		httpx.WriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.ApiSuccessResponse(http.StatusOK, "Logout successful", nil))
}

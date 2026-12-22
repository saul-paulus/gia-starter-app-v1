package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gia-starter-app-V1/internal/modules/auth/dto"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type stubAuthService struct {
	loginResp    *dto.LoginResponse
	loginErr     error
	refreshResp  *dto.LoginResponse
	refreshErr   error
	logoutErr    error
	logoutReq    dto.LogoutRequest
	logoutToken  string
	refreshToken string
}

func (s *stubAuthService) Login(context.Context, dto.LoginRequest) (*dto.LoginResponse, error) {
	return s.loginResp, s.loginErr
}

func (s *stubAuthService) Refresh(_ context.Context, req dto.RefreshRequest) (*dto.LoginResponse, error) {
	s.refreshToken = req.RefreshToken
	return s.refreshResp, s.refreshErr
}

func (s *stubAuthService) Logout(_ context.Context, req dto.LogoutRequest, accessToken string) error {
	s.logoutReq = req
	s.logoutToken = accessToken
	return s.logoutErr
}

func newAuthTestRouter(service *stubAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewAuthHandler(service)
	router.POST("/auth/login", handler.Login)
	router.POST("/auth/refresh", handler.Refresh)
	router.POST("/auth/logout", handler.Logout)
	return router
}

func TestAuthHandlers(t *testing.T) {
	service := &stubAuthService{
		loginResp: &dto.LoginResponse{
			AccessToken: "access", RefreshToken: "refresh", TokenType: "Bearer", ExpiresIn: 3600,
		},
		refreshResp: &dto.LoginResponse{
			AccessToken: "new-access", RefreshToken: "new-refresh", TokenType: "Bearer", ExpiresIn: 3600,
		},
	}
	router := newAuthTestRouter(service)

	// Login
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"a@b.com","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), `"refresh_token":"refresh"`)

	// Refresh
	req = httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"refresh"}`))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "refresh", service.refreshToken)
	assert.Contains(t, resp.Body.String(), `"refresh_token":"new-refresh"`)

	// Logout without body
	req = httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer access")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "access", service.logoutToken)
	assert.Empty(t, service.logoutReq.RefreshToken)

	// Logout with refresh token
	req = httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(`{"refresh_token":"new-refresh"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer new-access")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "new-refresh", service.logoutReq.RefreshToken)
}

func TestAuthHandlerErrorResponses(t *testing.T) {
	service := &stubAuthService{
		refreshErr: appErrors.NewAppError(http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "invalid or expired refresh token"),
		logoutErr:  appErrors.ErrUnauthorized,
	}
	router := newAuthTestRouter(service)

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), "VALIDATION_ERROR")

	req = httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"used"}`))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), "INVALID_REFRESH_TOKEN")

	req = httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(`not-json`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer access")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), "VALIDATION_ERROR")
}

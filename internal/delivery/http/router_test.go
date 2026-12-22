package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gia-starter-app-V1/internal/infrastructure/config"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func testConfig() *config.Config {
	return &config.Config{
		App: config.AppConfig{
			Name:           "Test App",
			Port:           8081,
			Env:            "development",
			SwaggerEnabled: true,
		},
		Auth: config.AuthConfig{
			JWTSecret:              "test-secret-with-at-least-32-bytes",
			TokenTTLMinutes:        60,
			RefreshTokenTTLMinutes: 10080,
			LoginRateLimit:         2,
			LoginRateWindowSeconds: 60,
		},
	}
}

func testRouter(t *testing.T, cfg *config.Config) (*gin.Engine, sqlmock.Sqlmock) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	router := gin.New()
	SetupRouter(router, db, cfg)
	return router, mock
}

func TestSwaggerAccessControl(t *testing.T) {
	devCfg := testConfig()
	devRouter, _ := testRouter(t, devCfg)
	resp := httptest.NewRecorder()
	devRouter.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	assert.Equal(t, http.StatusOK, resp.Code)

	prodCfg := testConfig()
	prodCfg.App.Env = "production"
	prodRouter, _ := testRouter(t, prodCfg)
	resp = httptest.NewRecorder()
	prodRouter.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	assert.Equal(t, http.StatusUnauthorized, resp.Code)

	disabledCfg := testConfig()
	disabledCfg.App.SwaggerEnabled = false
	disabledRouter, _ := testRouter(t, disabledCfg)
	resp = httptest.NewRecorder()
	disabledRouter.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestHealthCheck(t *testing.T) {
	router, _ := testRouter(t, testConfig())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), `"status":"UP OK"`)
}

func TestLoginRateLimitApplied(t *testing.T) {
	router, _ := testRouter(t, testConfig())

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.0.2.55:12345"
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.0.2.55:12345"
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusTooManyRequests, resp.Code)
	assert.Contains(t, resp.Body.String(), "RATE_LIMIT_EXCEEDED")
	assert.NotEmpty(t, resp.Header().Get("Retry-After"))
}

func TestLogoutRequiresAuthentication(t *testing.T) {
	router, _ := testRouter(t, testConfig())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil))
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gia-starter-app-V1/internal/modules/users/dto"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErr "gia-starter-app-V1/internal/shared/errors"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubUsersService struct {
	list       []dto.UserResponse
	one        *dto.UserResponse
	createErr  error
	updateResp *dto.UserResponse
	updateErr  error
	deleteErr  error
	actingID   uint
	updatedID  uint
	deletedID  uint
}

func (s *stubUsersService) CreateUser(context.Context, dto.CreateUser) error { return s.createErr }
func (s *stubUsersService) GetUser(_ context.Context, id uint) (*dto.UserResponse, error) {
	if s.one != nil && s.one.ID == id {
		return s.one, nil
	}
	return nil, appErr.ErrNotFound
}
func (s *stubUsersService) ListUsers(context.Context) ([]dto.UserResponse, error) {
	return s.list, nil
}
func (s *stubUsersService) UpdateUser(_ context.Context, actingID, id uint, _ dto.UpdateUser) (*dto.UserResponse, error) {
	s.actingID, s.updatedID = actingID, id
	return s.updateResp, s.updateErr
}
func (s *stubUsersService) DeleteUser(_ context.Context, actingID, id uint) error {
	s.actingID, s.deletedID = actingID, id
	return s.deleteErr
}

func newUsersTestRouter(service *stubUsersService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(usersAuthContext())
	handler := NewUsersHandler(service)
	router.GET("/users", handler.Index)
	router.GET("/users/:id", handler.GetUserHandler)
	router.POST("/users", handler.CreateUserHandler)
	router.PUT("/users/:id", handler.UpdateUserHandler)
	router.DELETE("/users/:id", handler.DeleteUserHandler)
	return router
}

func usersAuthContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(sharedAuth.UserIDContextKey, uint(1))
		c.Next()
	}
}

func TestUsersCRUDHandlers(t *testing.T) {
	service := &stubUsersService{
		list:       []dto.UserResponse{{ID: 1, Username: "admin"}, {ID: 2, Username: "rio"}},
		one:        &dto.UserResponse{ID: 2, Username: "rio", Email: "rio@example.com"},
		updateResp: &dto.UserResponse{ID: 2, Username: "rio-updated"},
	}
	router := newUsersTestRouter(service)

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/users", nil))
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), `"rio"`)

	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/users/2", nil))
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), "rio@example.com")

	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/users/99", nil))
	assert.Equal(t, http.StatusNotFound, resp.Code)

	req := httptest.NewRequest(http.MethodPut, "/users/2", strings.NewReader(`{"username":"rio-updated"}`))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), "rio-updated")

	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodDelete, "/users/2", nil))
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, uint(2), service.deletedID)
}

func TestUsersHandlerValidationAndErrors(t *testing.T) {
	service := &stubUsersService{createErr: appErr.ErrNotFound, deleteErr: appErr.ErrNotFound}
	router := gin.New()
	handler := NewUsersHandler(service)
	router.Use(usersAuthContext())
	router.POST("/users", handler.CreateUserHandler)
	router.PUT("/users/:id", handler.UpdateUserHandler)
	router.DELETE("/users/:id", handler.DeleteUserHandler)

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), "VALIDATION_ERROR")

	req = httptest.NewRequest(http.MethodPut, "/users/abc", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), "invalid user id")

	req = httptest.NewRequest(http.MethodPut, "/users/7", strings.NewReader(`{"role_id":99}`))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Contains(t, resp.Body.String(), "VALIDATION_ERROR")

	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodDelete, "/users/99", nil))
	assert.Equal(t, http.StatusNotFound, resp.Code)

	require.Equal(t, uint(1), service.actingID)
}

package services

import (
	"net/http"
	"strings"
	"testing"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/repositories/mocks"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestCreateUserSuccess(t *testing.T) {
	req := validCreateUserRequest()
	req.Username = "  john_doe  "
	req.Email = "  JOHN@EXAMPLE.COM  "

	var createdUser *domain.Users
	mockRepo := &mocks.UsersRepositoryMock{
		FindByEmailUserFunc: func(email string) (*domain.Users, error) {
			assert.Equal(t, "john@example.com", email)
			return nil, gorm.ErrRecordNotFound
		},
		CreateUserFunc: func(user *domain.Users) error {
			createdUser = user
			return nil
		},
	}

	err := NewUsersService(mockRepo).CreateUser(req)
	require.NoError(t, err)
	require.NotNil(t, createdUser)
	assert.Equal(t, "john_doe", createdUser.Username)
	assert.Equal(t, "john@example.com", createdUser.Email)
	assert.Equal(t, constant.RoleUser, createdUser.RoleID)
	assert.True(t, createdUser.IsActive)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(createdUser.Password), []byte(req.Password)))
}

func TestCreateUserAllowsEmptyUserWithRecordNotFound(t *testing.T) {
	mockRepo := &mocks.UsersRepositoryMock{
		FindByEmailUserFunc: func(string) (*domain.Users, error) {
			return &domain.Users{}, gorm.ErrRecordNotFound
		},
		CreateUserFunc: func(*domain.Users) error { return nil },
	}

	err := NewUsersService(mockRepo).CreateUser(validCreateUserRequest())
	assert.NoError(t, err)
}

func TestCreateUserErrors(t *testing.T) {
	tests := []struct {
		name          string
		mutateRequest func(*dto.CreateUser)
		mockFindEmail func(string) (*domain.Users, error)
		mockCreate    func(*domain.Users) error
		wantStatus    int
		wantCode      string
	}{
		{
			name: "email already exists",
			mockFindEmail: func(string) (*domain.Users, error) {
				return &domain.Users{ID: 1}, nil
			},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_EXISTS",
		},
		{
			name: "find email database error",
			mockFindEmail: func(string) (*domain.Users, error) {
				return nil, gorm.ErrInvalidDB
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name: "create database error",
			mockFindEmail: func(string) (*domain.Users, error) {
				return nil, gorm.ErrRecordNotFound
			},
			mockCreate: func(*domain.Users) error {
				return gorm.ErrInvalidDB
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name: "concurrent duplicate email",
			mockFindEmail: func(string) (*domain.Users, error) {
				return nil, gorm.ErrRecordNotFound
			},
			mockCreate: func(*domain.Users) error {
				return &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}
			},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_EXISTS",
		},
		{
			name: "duplicate username",
			mockFindEmail: func(string) (*domain.Users, error) {
				return nil, gorm.ErrRecordNotFound
			},
			mockCreate: func(*domain.Users) error {
				return &pgconn.PgError{Code: "23505", ConstraintName: "users_username_key"}
			},
			wantStatus: http.StatusConflict,
			wantCode:   "USERNAME_EXISTS",
		},
		{
			name: "password exceeds bcrypt byte limit",
			mutateRequest: func(req *dto.CreateUser) {
				req.Password = strings.Repeat("a", 73)
			},
			mockFindEmail: func(string) (*domain.Users, error) {
				t.Fatal("repository must not be called for an oversized password")
				return nil, nil
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name: "username is whitespace only",
			mutateRequest: func(req *dto.CreateUser) {
				req.Username = "   "
			},
			mockFindEmail: func(string) (*domain.Users, error) {
				t.Fatal("repository must not be called for invalid username")
				return nil, nil
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name: "username too short after trim",
			mutateRequest: func(req *dto.CreateUser) {
				req.Username = "  a  "
			},
			mockFindEmail: func(string) (*domain.Users, error) {
				t.Fatal("repository must not be called for invalid username")
				return nil, nil
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := validCreateUserRequest()
			if tc.mutateRequest != nil {
				tc.mutateRequest(&req)
			}
			mockRepo := &mocks.UsersRepositoryMock{
				FindByEmailUserFunc: tc.mockFindEmail,
				CreateUserFunc:      tc.mockCreate,
			}

			err := NewUsersService(mockRepo).CreateUser(req)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

func validCreateUserRequest() dto.CreateUser {
	return dto.CreateUser{
		Username: "john_doe",
		Email:    "john@example.com",
		Password: "secretpassword",
	}
}

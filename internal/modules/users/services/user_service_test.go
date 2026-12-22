package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/ports"
	"gia-starter-app-V1/internal/modules/users/repositories/mocks"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubHasher struct {
	hash   string
	err    error
	input  string
	called bool
}

func (s *stubHasher) Hash(password string) (string, error) {
	s.called = true
	s.input = password
	if s.err != nil {
		return "", s.err
	}
	if s.hash != "" {
		return s.hash, nil
	}
	return "hashed:" + password, nil
}

func TestCreateUserSuccess(t *testing.T) {
	req := validCreateUserRequest()
	req.Username = "  john_doe  "
	req.Email = "  JOHN@EXAMPLE.COM  "

	var createdUser *domain.User
	mockRepo := &mocks.UsersRepositoryMock{
		FindByEmailUserFunc: func(_ context.Context, email string) (*domain.User, error) {
			assert.Equal(t, "john@example.com", email)
			return nil, ports.ErrNotFound
		},
		CreateUserFunc: func(_ context.Context, user domain.User) error {
			createdUser = &user
			return nil
		},
	}
	hasher := &stubHasher{hash: "hashed-password"}

	err := NewUsersService(mockRepo, hasher).CreateUser(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, createdUser)
	assert.Equal(t, "john_doe", createdUser.Username)
	assert.Equal(t, "john@example.com", createdUser.Email)
	assert.Equal(t, constant.RoleUser, createdUser.RoleID)
	assert.True(t, createdUser.IsActive)
	assert.Equal(t, domain.PasswordHash("hashed-password"), createdUser.PasswordHash)
	assert.True(t, hasher.called)
}

func TestCreateUserAllowsEmptyUserWithRecordNotFound(t *testing.T) {
	mockRepo := &mocks.UsersRepositoryMock{
		FindByEmailUserFunc: func(context.Context, string) (*domain.User, error) {
			return &domain.User{}, ports.ErrNotFound
		},
		CreateUserFunc: func(context.Context, domain.User) error { return nil },
	}

	err := NewUsersService(mockRepo, &stubHasher{}).CreateUser(context.Background(), validCreateUserRequest())
	assert.NoError(t, err)
}

func TestCreateUserErrors(t *testing.T) {
	tests := []struct {
		name          string
		mutateRequest func(*dto.CreateUser)
		mockFindEmail func(context.Context, string) (*domain.User, error)
		mockCreate    func(context.Context, domain.User) error
		hasher        *stubHasher
		wantStatus    int
		wantCode      string
	}{
		{
			name: "email already exists",
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				return &domain.User{ID: 1}, nil
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_EXISTS",
		},
		{
			name: "find email database error",
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				return nil, errors.New("db error")
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name: "create database error",
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				return nil, ports.ErrNotFound
			},
			mockCreate: func(context.Context, domain.User) error {
				return errors.New("db error")
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name: "concurrent duplicate email",
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				return nil, ports.ErrNotFound
			},
			mockCreate: func(context.Context, domain.User) error {
				return &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_EXISTS",
		},
		{
			name: "duplicate username",
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				return nil, ports.ErrNotFound
			},
			mockCreate: func(context.Context, domain.User) error {
				return &pgconn.PgError{Code: "23505", ConstraintName: "users_username_key"}
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusConflict,
			wantCode:   "USERNAME_EXISTS",
		},
		{
			name: "password exceeds bcrypt byte limit",
			mutateRequest: func(req *dto.CreateUser) {
				req.Password = strings.Repeat("a", 73)
			},
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				t.Fatal("repository must not be called for an oversized password")
				return nil, nil
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name: "username is whitespace only",
			mutateRequest: func(req *dto.CreateUser) {
				req.Username = "   "
			},
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				t.Fatal("repository must not be called for invalid username")
				return nil, nil
			},
			hasher:     &stubHasher{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name: "username too short after trim",
			mutateRequest: func(req *dto.CreateUser) {
				req.Username = "  a  "
			},
			mockFindEmail: func(context.Context, string) (*domain.User, error) {
				t.Fatal("repository must not be called for invalid username")
				return nil, nil
			},
			hasher:     &stubHasher{},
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

			err := NewUsersService(mockRepo, tc.hasher).CreateUser(context.Background(), req)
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

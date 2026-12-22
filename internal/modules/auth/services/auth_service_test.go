package services

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"gia-starter-app-V1/internal/modules/auth/domain"
	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/repositories/mocks"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const testJWTSecret = "test-secret-with-at-least-32-bytes"

func TestLoginSuccess(t *testing.T) {
	password := "secretpassword"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo := &mocks.AuthRepositoryMock{
		FindByEmailFunc: func(email string) (*domain.AuthUser, error) {
			assert.Equal(t, "admin@example.com", email)
			return &domain.AuthUser{
				ID:       42,
				Email:    email,
				Password: string(hashedPassword),
				RoleID:   constant.RoleAdmin,
				IsActive: true,
			}, nil
		},
	}

	fixedNow := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	service := NewAuthService(repo, testJWTSecret, time.Hour).(*authService)
	service.now = func() time.Time { return fixedNow }

	result, err := service.Login(dto.LoginRequest{
		Email:    "  ADMIN@EXAMPLE.COM  ",
		Password: password,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Bearer", result.TokenType)
	assert.Equal(t, int64(3600), result.ExpiresIn)

	claims := &sharedAuth.Claims{}
	token, err := jwt.ParseWithClaims(result.AccessToken, claims, func(*jwt.Token) (any, error) {
		return []byte(testJWTSecret), nil
	}, jwt.WithIssuer(sharedAuth.TokenIssuer), jwt.WithAudience(sharedAuth.TokenAudience), jwt.WithExpirationRequired(), jwt.WithTimeFunc(func() time.Time { return fixedNow }))
	require.NoError(t, err)
	assert.True(t, token.Valid)
	assert.Equal(t, strconv.Itoa(42), claims.Subject)
	assert.Equal(t, constant.RoleAdmin, claims.Role)
	assert.Equal(t, fixedNow.Add(time.Hour).Unix(), claims.ExpiresAt.Unix())
}

func TestLoginErrors(t *testing.T) {
	password := "secretpassword"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	activeUser := func() *domain.AuthUser {
		return &domain.AuthUser{ID: 1, Password: string(hashedPassword), RoleID: constant.RoleUser, IsActive: true}
	}

	tests := []struct {
		name       string
		secret     string
		ttl        time.Duration
		password   string
		findUser   func() (*domain.AuthUser, error)
		wantStatus int
		wantCode   string
	}{
		{
			name:     "invalid auth configuration",
			secret:   "short",
			ttl:      time.Hour,
			password: password,
			findUser: func() (*domain.AuthUser, error) {
				t.Fatal("repository must not be called with invalid auth configuration")
				return nil, nil
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name:       "email not found",
			secret:     testJWTSecret,
			ttl:        time.Hour,
			password:   password,
			findUser:   func() (*domain.AuthUser, error) { return nil, gorm.ErrRecordNotFound },
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
		{
			name:       "database error",
			secret:     testJWTSecret,
			ttl:        time.Hour,
			password:   password,
			findUser:   func() (*domain.AuthUser, error) { return nil, gorm.ErrInvalidDB },
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name:     "inactive user",
			secret:   testJWTSecret,
			ttl:      time.Hour,
			password: password,
			findUser: func() (*domain.AuthUser, error) {
				user := activeUser()
				user.IsActive = false
				return user, nil
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
		{
			name:       "wrong password",
			secret:     testJWTSecret,
			ttl:        time.Hour,
			password:   "wrong-password",
			findUser:   func() (*domain.AuthUser, error) { return activeUser(), nil },
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mocks.AuthRepositoryMock{
				FindByEmailFunc: func(string) (*domain.AuthUser, error) { return tc.findUser() },
			}
			service := NewAuthService(repo, tc.secret, tc.ttl)
			result, err := service.Login(dto.LoginRequest{Email: "user@example.com", Password: tc.password})
			assert.Nil(t, result)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

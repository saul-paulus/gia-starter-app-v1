package services

import (
	"context"
	"net/http"
	"testing"

	"gia-starter-app-V1/internal/modules/auth/domain"
	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/ports"
	"gia-starter-app-V1/internal/modules/auth/repositories/mocks"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type stubPasswordVerifier struct {
	err      error
	called   bool
	hash     string
	password string
}

func (s *stubPasswordVerifier) Compare(hashedPassword, password string) error {
	s.called = true
	s.hash = hashedPassword
	s.password = password
	return s.err
}

type stubTokenIssuer struct {
	token     string
	expiresIn int64
	err       error
	called    bool
	claims    ports.AccessTokenClaims
}

func (s *stubTokenIssuer) IssueAccessToken(_ context.Context, claims ports.AccessTokenClaims) (string, int64, error) {
	s.called = true
	s.claims = claims
	if s.err != nil {
		return "", 0, s.err
	}
	if s.token == "" {
		s.token = "access-token"
	}
	if s.expiresIn == 0 {
		s.expiresIn = 3600
	}
	return s.token, s.expiresIn, nil
}

func TestLoginSuccess(t *testing.T) {
	repo := &mocks.AuthRepositoryMock{
		FindByEmailFunc: func(_ context.Context, email string) (*domain.AuthAccount, error) {
			assert.Equal(t, "admin@example.com", email)
			return &domain.AuthAccount{
				ID:           42,
				Email:        email,
				PasswordHash: "stored-hash",
				RoleID:       constant.RoleAdmin,
				IsActive:     true,
			}, nil
		},
	}
	verifier := &stubPasswordVerifier{}
	issuer := &stubTokenIssuer{token: "jwt-token", expiresIn: 3600}
	service := NewAuthService(repo, issuer, verifier)

	result, err := service.Login(context.Background(), dto.LoginRequest{
		Email:    "  ADMIN@EXAMPLE.COM  ",
		Password: "secretpassword",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Bearer", result.TokenType)
	assert.Equal(t, int64(3600), result.ExpiresIn)
	assert.Equal(t, "jwt-token", result.AccessToken)
	assert.True(t, verifier.called)
	assert.Equal(t, "stored-hash", verifier.hash)
	assert.Equal(t, "secretpassword", verifier.password)
	assert.True(t, issuer.called)
	assert.Equal(t, uint(42), issuer.claims.UserID)
	assert.Equal(t, constant.RoleAdmin, issuer.claims.RoleID)
}

func TestLoginErrors(t *testing.T) {
	activeUser := &domain.AuthAccount{ID: 1, PasswordHash: "stored-hash", RoleID: constant.RoleUser, IsActive: true}

	tests := []struct {
		name       string
		findUser   func() (*domain.AuthAccount, error)
		verifier   *stubPasswordVerifier
		issuer     *stubTokenIssuer
		wantStatus int
		wantCode   string
	}{
		{
			name:       "email not found",
			findUser:   func() (*domain.AuthAccount, error) { return nil, gorm.ErrRecordNotFound },
			verifier:   &stubPasswordVerifier{},
			issuer:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
		{
			name:       "database error",
			findUser:   func() (*domain.AuthAccount, error) { return nil, gorm.ErrInvalidDB },
			verifier:   &stubPasswordVerifier{},
			issuer:     &stubTokenIssuer{},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
		{
			name: "inactive user",
			findUser: func() (*domain.AuthAccount, error) {
				u := *activeUser
				u.IsActive = false
				return &u, nil
			},
			verifier:   &stubPasswordVerifier{},
			issuer:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
		{
			name:       "wrong password",
			findUser:   func() (*domain.AuthAccount, error) { return activeUser, nil },
			verifier:   &stubPasswordVerifier{err: assert.AnError},
			issuer:     &stubTokenIssuer{},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_CREDENTIALS",
		},
		{
			name:       "token issuer error",
			findUser:   func() (*domain.AuthAccount, error) { return activeUser, nil },
			verifier:   &stubPasswordVerifier{},
			issuer:     &stubTokenIssuer{err: appErrors.ErrInternal},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mocks.AuthRepositoryMock{
				FindByEmailFunc: func(context.Context, string) (*domain.AuthAccount, error) { return tc.findUser() },
			}
			service := NewAuthService(repo, tc.issuer, tc.verifier)
			result, err := service.Login(context.Background(), dto.LoginRequest{Email: "user@example.com", Password: "secretpassword"})
			assert.Nil(t, result)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

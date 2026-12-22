package services

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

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

type stubClock struct{ now time.Time }

func (s stubClock) Now() time.Time { return s.now }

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

type stubTokenParser struct {
	identity *ports.AccessTokenIdentity
	err      error
	token    string
}

func (s *stubTokenParser) Parse(_ context.Context, token string) (*ports.AccessTokenIdentity, error) {
	s.token = token
	return s.identity, s.err
}

type stubRefreshGenerator struct {
	token     string
	expiresAt time.Time
	err       error
}

func (s *stubRefreshGenerator) Generate() (string, time.Time, error) {
	if s.err != nil {
		return "", time.Time{}, s.err
	}
	if s.token == "" {
		s.token = "refresh-token"
	}
	if s.expiresAt.IsZero() {
		s.expiresAt = time.Now().Add(24 * time.Hour)
	}
	return s.token, s.expiresAt, nil
}

type stubRefreshTokenStore struct {
	saved      map[string]uint
	records    map[string]*domain.RefreshToken
	findErr    error
	saveErr    error
	rotateErr  error
	revokeErr  error
	rotatedOld string
	rotatedNew string
	revoked    string
}

func (s *stubRefreshTokenStore) Save(_ context.Context, tokenHash string, userID uint, _ time.Time) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	if s.saved == nil {
		s.saved = map[string]uint{}
	}
	s.saved[tokenHash] = userID
	return nil
}

func (s *stubRefreshTokenStore) FindByHash(_ context.Context, tokenHash string) (*domain.RefreshToken, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}
	if rec, ok := s.records[tokenHash]; ok {
		return rec, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubRefreshTokenStore) Rotate(_ context.Context, oldHash, newHash string, userID uint, newExpiresAt, now time.Time) error {
	if s.rotateErr != nil {
		return s.rotateErr
	}
	s.rotatedOld = oldHash
	s.rotatedNew = newHash
	if s.saved == nil {
		s.saved = map[string]uint{}
	}
	s.saved[newHash] = userID
	if s.records == nil {
		s.records = map[string]*domain.RefreshToken{}
	}
	revokedAt := now
	s.records[oldHash].RevokedAt = &revokedAt
	s.records[newHash] = &domain.RefreshToken{UserID: userID, TokenHash: newHash, ExpiresAt: newExpiresAt}
	return nil
}

func (s *stubRefreshTokenStore) Revoke(_ context.Context, tokenHash string, _ time.Time) error {
	if s.revokeErr != nil {
		return s.revokeErr
	}
	s.revoked = tokenHash
	return nil
}

type stubAccessTokenRevocation struct {
	err     error
	jti     string
	userID  uint
	revoked bool
}

func (s *stubAccessTokenRevocation) Revoke(_ context.Context, jti string, userID uint, _ time.Time, _ time.Time) error {
	s.jti = jti
	s.userID = userID
	return s.err
}

func (s *stubAccessTokenRevocation) IsRevoked(_ context.Context, _ string) (bool, error) {
	return s.revoked, s.err
}

func newDeps() Dependencies {
	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	return Dependencies{
		Repository: &mocks.AuthRepositoryMock{},
		TokenIssuer: &stubTokenIssuer{
			token:     "jwt-token",
			expiresIn: 3600,
		},
		TokenParser: &stubTokenParser{
			identity: &ports.AccessTokenIdentity{JTI: "jti-1", UserID: 42, RoleID: constant.RoleAdmin, ExpiresAt: now.Add(time.Hour)},
		},
		PasswordVerifier:      &stubPasswordVerifier{},
		RefreshTokens:         &stubRefreshTokenStore{},
		RefreshTokenGenerator: &stubRefreshGenerator{token: "refresh-token", expiresAt: now.Add(24 * time.Hour)},
		AccessTokenRevocation: &stubAccessTokenRevocation{},
		Clock:                 stubClock{now: now},
	}
}

func TestLoginSuccess(t *testing.T) {
	deps := newDeps()
	deps.Repository = &mocks.AuthRepositoryMock{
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
	verifier := deps.PasswordVerifier.(*stubPasswordVerifier)
	issuer := deps.TokenIssuer.(*stubTokenIssuer)
	refreshStore := deps.RefreshTokens.(*stubRefreshTokenStore)

	result, err := NewAuthService(deps).Login(context.Background(), dto.LoginRequest{
		Email:    "  ADMIN@EXAMPLE.COM  ",
		Password: "secretpassword",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Bearer", result.TokenType)
	assert.Equal(t, int64(3600), result.ExpiresIn)
	assert.Equal(t, "jwt-token", result.AccessToken)
	assert.Equal(t, "refresh-token", result.RefreshToken)
	assert.True(t, verifier.called)
	assert.Equal(t, "stored-hash", verifier.hash)
	assert.Equal(t, "secretpassword", verifier.password)
	assert.True(t, issuer.called)
	assert.Equal(t, uint(42), issuer.claims.UserID)
	assert.Equal(t, constant.RoleAdmin, issuer.claims.RoleID)
	assert.Equal(t, uint(42), refreshStore.saved[domain.HashRefreshToken("refresh-token")])
}

func TestLoginErrors(t *testing.T) {
	activeUser := &domain.AuthAccount{ID: 1, PasswordHash: "stored-hash", RoleID: constant.RoleUser, IsActive: true}

	tests := []struct {
		name       string
		findUser   func() (*domain.AuthAccount, error)
		verifier   *stubPasswordVerifier
		issuer     *stubTokenIssuer
		mutate     func(*Dependencies)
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
		{
			name:       "refresh token persistence error",
			findUser:   func() (*domain.AuthAccount, error) { return activeUser, nil },
			verifier:   &stubPasswordVerifier{},
			issuer:     &stubTokenIssuer{},
			mutate:     func(d *Dependencies) { d.RefreshTokens = &stubRefreshTokenStore{saveErr: errors.New("db down")} },
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deps := newDeps()
			deps.Repository = &mocks.AuthRepositoryMock{
				FindByEmailFunc: func(context.Context, string) (*domain.AuthAccount, error) { return tc.findUser() },
			}
			deps.PasswordVerifier = tc.verifier
			deps.TokenIssuer = tc.issuer
			if tc.mutate != nil {
				tc.mutate(&deps)
			}
			result, err := NewAuthService(deps).Login(context.Background(), dto.LoginRequest{Email: "user@example.com", Password: "secretpassword"})
			assert.Nil(t, result)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

func TestRefreshSuccessRotatesToken(t *testing.T) {
	deps := newDeps()
	now := deps.Clock.Now()
	oldHash := domain.HashRefreshToken("old-refresh-token")
	deps.RefreshTokens = &stubRefreshTokenStore{
		records: map[string]*domain.RefreshToken{
			oldHash: {UserID: 42, TokenHash: oldHash, ExpiresAt: now.Add(time.Hour)},
		},
	}
	deps.Repository = &mocks.AuthRepositoryMock{
		FindByIDFunc: func(_ context.Context, userID uint) (*domain.AuthAccount, error) {
			assert.Equal(t, uint(42), userID)
			return &domain.AuthAccount{ID: 42, RoleID: constant.RoleUser, IsActive: true}, nil
		},
	}
	store := deps.RefreshTokens.(*stubRefreshTokenStore)

	result, err := NewAuthService(deps).Refresh(context.Background(), dto.RefreshRequest{RefreshToken: "old-refresh-token"})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "jwt-token", result.AccessToken)
	assert.Equal(t, "refresh-token", result.RefreshToken)
	assert.Equal(t, oldHash, store.rotatedOld)
	assert.Equal(t, domain.HashRefreshToken("refresh-token"), store.rotatedNew)
	assert.NotNil(t, store.records[oldHash].RevokedAt)
}

func TestRefreshRejectsInvalidTokens(t *testing.T) {
	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	activeHash := domain.HashRefreshToken("active-token")
	revokedAt := now.Add(-time.Minute)

	tests := []struct {
		name       string
		token      string
		mutate     func(*Dependencies)
		wantStatus int
		wantCode   string
	}{
		{
			name:       "empty token",
			token:      "  ",
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:       "unknown token",
			token:      "unknown-token",
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:  "revoked token",
			token: "active-token",
			mutate: func(d *Dependencies) {
				store := d.RefreshTokens.(*stubRefreshTokenStore)
				store.records[activeHash].RevokedAt = &revokedAt
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:  "expired token",
			token: "active-token",
			mutate: func(d *Dependencies) {
				d.RefreshTokens.(*stubRefreshTokenStore).records[activeHash].ExpiresAt = now.Add(-time.Minute)
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:  "inactive user",
			token: "active-token",
			mutate: func(d *Dependencies) {
				d.Repository = &mocks.AuthRepositoryMock{
					FindByIDFunc: func(context.Context, uint) (*domain.AuthAccount, error) {
						return &domain.AuthAccount{ID: 42, IsActive: false}, nil
					},
				}
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:  "concurrent rotation failure",
			token: "active-token",
			mutate: func(d *Dependencies) {
				d.RefreshTokens.(*stubRefreshTokenStore).rotateErr = domain.ErrRefreshTokenInvalid
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "INVALID_REFRESH_TOKEN",
		},
		{
			name:  "store error",
			token: "active-token",
			mutate: func(d *Dependencies) {
				d.RefreshTokens.(*stubRefreshTokenStore).findErr = errors.New("db down")
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   appErrors.ErrInternal.Code,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deps := newDeps()
			deps.RefreshTokens = &stubRefreshTokenStore{
				records: map[string]*domain.RefreshToken{
					activeHash: {UserID: 42, TokenHash: activeHash, ExpiresAt: now.Add(time.Hour)},
				},
			}
			deps.Repository = &mocks.AuthRepositoryMock{
				FindByIDFunc: func(context.Context, uint) (*domain.AuthAccount, error) {
					return &domain.AuthAccount{ID: 42, RoleID: constant.RoleUser, IsActive: true}, nil
				},
			}
			if tc.mutate != nil {
				tc.mutate(&deps)
			}

			result, err := NewAuthService(deps).Refresh(context.Background(), dto.RefreshRequest{RefreshToken: tc.token})
			assert.Nil(t, result)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

func TestLogoutRevokesAccessAndRefreshTokens(t *testing.T) {
	deps := newDeps()
	revocations := deps.AccessTokenRevocation.(*stubAccessTokenRevocation)
	refreshStore := deps.RefreshTokens.(*stubRefreshTokenStore)

	err := NewAuthService(deps).Logout(context.Background(), dto.LogoutRequest{RefreshToken: "refresh-token"}, "jwt-token")
	require.NoError(t, err)
	assert.Equal(t, "jti-1", revocations.jti)
	assert.Equal(t, uint(42), revocations.userID)
	assert.Equal(t, domain.HashRefreshToken("refresh-token"), refreshStore.revoked)
	assert.Equal(t, "jwt-token", deps.TokenParser.(*stubTokenParser).token)
}

func TestLogoutWithoutRefreshTokenAndInvalidAccessToken(t *testing.T) {
	deps := newDeps()
	require.NoError(t, NewAuthService(deps).Logout(context.Background(), dto.LogoutRequest{}, "jwt-token"))
	assert.Empty(t, deps.RefreshTokens.(*stubRefreshTokenStore).revoked)

	deps.TokenParser = &stubTokenParser{err: appErrors.ErrUnauthorized}
	err := NewAuthService(deps).Logout(context.Background(), dto.LogoutRequest{}, "bad-token")
	require.Error(t, err)
	assert.Equal(t, "UNAUTHORIZED", err.(*appErrors.AppError).Code)
}

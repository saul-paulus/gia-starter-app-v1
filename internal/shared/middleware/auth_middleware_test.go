package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRevocationChecker struct {
	revoked map[string]bool
	err     error
	jti     string
	called  bool
}

func (s *stubRevocationChecker) IsRevoked(_ context.Context, jti string) (bool, error) {
	s.called = true
	s.jti = jti
	return s.revoked[jti], s.err
}

type stubAuthorizer struct {
	role    int
	err     error
	called  bool
	userID  uint
	roles   []int
	context context.Context
}

func (s *stubAuthorizer) Authorize(ctx context.Context, userID uint, allowedRoles ...int) (int, error) {
	s.called = true
	s.context = ctx
	s.userID = userID
	s.roles = append([]int(nil), allowedRoles...)
	return s.role, s.err
}

func TestAuthenticate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "middleware-secret-with-32-bytes-minimum"

	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{
			name:       "valid token reaches next handler",
			header:     "Bearer " + createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			wantStatus: http.StatusOK,
		},
		{
			name:       "expired token",
			header:     "Bearer " + createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(-time.Hour)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid subject",
			header:     "Bearer " + createTestToken(t, secret, "not-a-number", constant.RoleAdmin, time.Now().Add(time.Hour)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong signing secret",
			header:     "Bearer " + createTestToken(t, "another-secret-with-32-bytes-minimum", "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing token",
			header:     "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "malformed authorization header",
			header:     "Basic credentials",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(Authenticate(secret, nil))
			router.GET("/protected", func(c *gin.Context) {
				userID, exists := c.Get(sharedAuth.UserIDContextKey)
				assert.True(t, exists)
				assert.Equal(t, uint(42), userID)
				c.Status(http.StatusOK)
			})

			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				request.Header.Set("Authorization", tc.header)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			assert.Equal(t, tc.wantStatus, response.Code)
		})
	}
}

func TestRequireRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "middleware-secret-with-32-bytes-minimum"

	tests := []struct {
		name       string
		token      string
		authorizer *stubAuthorizer
		wantStatus int
		wantCalled bool
	}{
		{
			name:       "valid admin token with active admin in db",
			token:      createTestToken(t, secret, "42", constant.RoleUser, time.Now().Add(time.Hour)),
			authorizer: &stubAuthorizer{role: constant.RoleAdmin},
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
		{
			name:       "active non-admin user is forbidden",
			token:      createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			authorizer: &stubAuthorizer{err: appErrors.ErrForbidden},
			wantStatus: http.StatusForbidden,
			wantCalled: true,
		},
		{
			name:       "inactive admin is forbidden",
			token:      createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			authorizer: &stubAuthorizer{err: appErrors.ErrForbidden},
			wantStatus: http.StatusForbidden,
			wantCalled: true,
		},
		{
			name:       "user not found returns unauthorized",
			token:      createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			authorizer: &stubAuthorizer{err: appErrors.ErrUnauthorized},
			wantStatus: http.StatusUnauthorized,
			wantCalled: true,
		},
		{
			name:       "authorizer internal error returns internal server error",
			token:      createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			authorizer: &stubAuthorizer{err: errors.New("db down")},
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(Authenticate(secret, nil))
			router.GET("/admin", RequireRoles(tc.authorizer, constant.RoleAdmin), func(c *gin.Context) {
				userID, exists := c.Get(sharedAuth.UserIDContextKey)
				assert.True(t, exists)
				assert.Equal(t, uint(42), userID)
				role, exists := c.Get(sharedAuth.UserRoleContextKey)
				assert.True(t, exists)
				assert.Equal(t, constant.RoleAdmin, role)
				c.Status(http.StatusOK)
			})

			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			request.Header.Set("Authorization", "Bearer "+tc.token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assert.Equal(t, tc.wantStatus, response.Code)
			assert.Equal(t, tc.wantCalled, tc.authorizer.called)
			if tc.wantCalled {
				assert.Equal(t, uint(42), tc.authorizer.userID)
				assert.Equal(t, []int{constant.RoleAdmin}, tc.authorizer.roles)
				assert.NotNil(t, tc.authorizer.context)
			}
		})
	}
}

func TestRequireRolesRequiresAuthenticatedContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	authorizer := &stubAuthorizer{role: constant.RoleAdmin}

	router := gin.New()
	router.GET("/admin", RequireRoles(authorizer, constant.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assert.Equal(t, http.StatusUnauthorized, response.Code)
	assert.False(t, authorizer.called)
}

func TestAuthenticateRevocation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "middleware-secret-with-32-bytes-minimum"

	tests := []struct {
		name        string
		jti         string
		checker     *stubRevocationChecker
		wantStatus  int
		wantChecked bool
	}{
		{
			name:        "active token passes",
			jti:         "jti-active",
			checker:     &stubRevocationChecker{revoked: map[string]bool{}},
			wantStatus:  http.StatusOK,
			wantChecked: true,
		},
		{
			name:        "revoked token is rejected",
			jti:         "jti-revoked",
			checker:     &stubRevocationChecker{revoked: map[string]bool{"jti-revoked": true}},
			wantStatus:  http.StatusUnauthorized,
			wantChecked: true,
		},
		{
			name:        "revocation store error returns internal error",
			jti:         "jti-error",
			checker:     &stubRevocationChecker{err: errors.New("db down")},
			wantStatus:  http.StatusInternalServerError,
			wantChecked: true,
		},
		{
			name:        "token without jti is rejected when checker is configured",
			jti:         "",
			checker:     &stubRevocationChecker{revoked: map[string]bool{}},
			wantStatus:  http.StatusUnauthorized,
			wantChecked: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(Authenticate(secret, tc.checker))
			router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusOK) })

			token := createTestTokenWithJTI(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour), tc.jti)
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assert.Equal(t, tc.wantStatus, response.Code)
			assert.Equal(t, tc.wantChecked, tc.checker.called)
			if tc.wantChecked {
				assert.Equal(t, tc.jti, tc.checker.jti)
			}
		})
	}
}

func createTestToken(t *testing.T, secret, subject string, role int, expiresAt time.Time) string {
	return createTestTokenWithJTI(t, secret, subject, role, expiresAt, "test-jti")
}

func createTestTokenWithJTI(t *testing.T, secret, subject string, role int, expiresAt time.Time, jti string) string {
	t.Helper()
	now := time.Now()
	claims := sharedAuth.Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    sharedAuth.TokenIssuer,
			Audience:  jwt.ClaimStrings{sharedAuth.TokenAudience},
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return token
}

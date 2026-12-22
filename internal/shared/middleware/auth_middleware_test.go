package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	"gia-starter-app-V1/internal/shared/constant"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupAuthMiddlewareDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)
	return db, mock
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
			router.Use(Authenticate(secret))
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
	const roleQuery = `SELECT "id_role","is_active" FROM "users" WHERE id = $1 LIMIT $2`

	tests := []struct {
		name       string
		token      string
		setupMock  func(sqlmock.Sqlmock)
		wantStatus int
	}{
		{
			name:  "valid admin token with active admin in db",
			token: createTestToken(t, secret, "42", constant.RoleUser, time.Now().Add(time.Hour)), // token role is not trusted for admin check
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(roleQuery)).
					WithArgs(uint(42), 1).
					WillReturnRows(sqlmock.NewRows([]string{"id_role", "is_active"}).AddRow(constant.RoleAdmin, true))
			},
			wantStatus: http.StatusOK,
		},
		{
			name:  "active non-admin user is forbidden",
			token: createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(roleQuery)).
					WithArgs(uint(42), 1).
					WillReturnRows(sqlmock.NewRows([]string{"id_role", "is_active"}).AddRow(constant.RoleUser, true))
			},
			wantStatus: http.StatusForbidden,
		},
		{
			name:  "inactive admin is forbidden",
			token: createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(roleQuery)).
					WithArgs(uint(42), 1).
					WillReturnRows(sqlmock.NewRows([]string{"id_role", "is_active"}).AddRow(constant.RoleAdmin, false))
			},
			wantStatus: http.StatusForbidden,
		},
		{
			name:  "user not found returns unauthorized",
			token: createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(roleQuery)).
					WithArgs(uint(42), 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:  "database error returns internal server error",
			token: createTestToken(t, secret, "42", constant.RoleAdmin, time.Now().Add(time.Hour)),
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(roleQuery)).
					WithArgs(uint(42), 1).
					WillReturnError(errors.New("db down"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := setupAuthMiddlewareDB(t)
			tc.setupMock(mock)

			router := gin.New()
			router.Use(Authenticate(secret))
			router.GET("/admin", RequireRoles(db, constant.RoleAdmin), func(c *gin.Context) {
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
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRequireRolesRequiresAuthenticatedContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock := setupAuthMiddlewareDB(t)

	router := gin.New()
	router.GET("/admin", RequireRoles(db, constant.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assert.Equal(t, http.StatusUnauthorized, response.Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func createTestToken(t *testing.T, secret, subject string, role int, expiresAt time.Time) string {
	t.Helper()
	now := time.Now()
	claims := sharedAuth.Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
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

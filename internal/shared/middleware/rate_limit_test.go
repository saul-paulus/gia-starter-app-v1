package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type stubRateLimiter struct {
	allowed    bool
	retryAfter time.Duration
	err        error
	keys       []string
}

func (s *stubRateLimiter) Allow(_ context.Context, key string) (bool, time.Duration, error) {
	s.keys = append(s.keys, key)
	return s.allowed, s.retryAfter, s.err
}

func TestRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		limiter    *stubRateLimiter
		wantStatus int
		wantRetry  string
		wantCode   string
	}{
		{
			name:       "allowed request passes",
			limiter:    &stubRateLimiter{allowed: true},
			wantStatus: http.StatusOK,
		},
		{
			name:       "blocked request returns 429 with Retry-After",
			limiter:    &stubRateLimiter{allowed: false, retryAfter: 42 * time.Second},
			wantStatus: http.StatusTooManyRequests,
			wantRetry:  "42",
			wantCode:   "RATE_LIMIT_EXCEEDED",
		},
		{
			name:       "limiter error returns 500 without leaking details",
			limiter:    &stubRateLimiter{err: errors.New("internal limiter details")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.Use(RateLimit(tc.limiter))
			router.POST("/auth/login", func(c *gin.Context) { c.Status(http.StatusOK) })

			request := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
			request.RemoteAddr = "192.0.2.10:12345"
			request.Header.Set("X-Forwarded-For", "203.0.113.99")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assert.Equal(t, tc.wantStatus, response.Code)
			assert.Equal(t, []string{"192.0.2.10"}, tc.limiter.keys)
			if tc.wantRetry != "" {
				assert.Equal(t, tc.wantRetry, response.Header().Get("Retry-After"))
			}
			if tc.wantCode != "" {
				assert.Contains(t, response.Body.String(), tc.wantCode)
			}
			assert.NotContains(t, response.Body.String(), "internal limiter details")
		})
	}
}

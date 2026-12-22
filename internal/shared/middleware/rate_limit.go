package middleware

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"time"

	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/httpx"

	"github.com/gin-gonic/gin"
)

// RateLimiter decides whether a request identified by key is allowed.
type RateLimiter interface {
	Allow(ctx context.Context, key string) (allowed bool, retryAfter time.Duration, err error)
}

// RateLimit protects an endpoint against brute-force attempts using the direct
// peer IP as the key (RemoteIP avoids spoofed X-Forwarded-For headers).
func RateLimit(limiter RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter, err := limiter.Allow(c.Request.Context(), c.RemoteIP())
		if err != nil {
			httpx.WriteError(c, appErrors.ErrInternal)
			c.Abort()
			return
		}
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			httpx.WriteError(c, appErrors.NewAppError(
				http.StatusTooManyRequests,
				"RATE_LIMIT_EXCEEDED",
				"too many attempts, please try again later",
			))
			c.Abort()
			return
		}
		c.Next()
	}
}

package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWriteError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "app error preserves status and code",
			err:        appErrors.NewAppError(http.StatusConflict, "EMAIL_EXISTS", "Email already registered"),
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_EXISTS",
		},
		{
			name:       "unhandled error is mapped to generic internal error",
			err:        errors.New("sensitive database details"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/err", func(c *gin.Context) { WriteError(c, tc.err) })
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/err", nil))

			assert.Equal(t, tc.wantStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.wantCode)
			assert.NotContains(t, recorder.Body.String(), "sensitive database details")
		})
	}
}

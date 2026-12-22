package httpx

import (
	"net/http"

	appErrors "gia-starter-app-V1/internal/shared/errors"
	"gia-starter-app-V1/internal/shared/response"

	"github.com/gin-gonic/gin"
)

func WriteError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	if appErr, ok := err.(*appErrors.AppError); ok {
		c.JSON(appErr.Status, response.ApiErrorResponse(appErr))
		return
	}
	c.JSON(http.StatusInternalServerError, response.ApiErrorResponse(appErrors.ErrInternal))
}

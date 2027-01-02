package middleware

import (
	"fmt"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/gin-gonic/gin"
)

func Recover() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		response.Error(c, apperrors.E("middleware", "recovered", apperrors.KindUnknown, fmt.Errorf("panic: %v", recovered)))
	})
}

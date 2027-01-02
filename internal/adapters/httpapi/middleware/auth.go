package middleware

import (
	"strings"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/gin-gonic/gin"
)

func Auth(auth ports.Token) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			response.Error(c, apperrors.E("middleware", "AuthMiddleware", apperrors.KindUnauthorized, apperrors.ErrMissingToken))
			return
		}

		token, found := strings.CutPrefix(token, "Bearer")
		if !found {
			response.Error(c, apperrors.E("middleware", "AuthMiddleware", apperrors.KindUnauthorized, apperrors.ErrInvalidAuthHeader))
			return
		}

		claims, err := auth.VerifyToken(c.Request.Context(), strings.TrimSpace(token), "access")
		if err != nil {
			response.Error(c, err)
			return
		}

		c.Set("role", claims.Rol)
		c.Set("userID", claims.Subject)

		c.Next()
	}
}

func RequireRol(role dto.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		value := c.GetString("role")
		if role != dto.Role(value) {
			response.Error(c, apperrors.E("middleware", "RequireRol", apperrors.KindForbidden, apperrors.ErrInsufficientRole))
			return
		}
		c.Next()
	}
}

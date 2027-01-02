package middleware

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/gin-gonic/gin"
)

func LimitGlobal(limiter ports.RateLimit) gin.HandlerFunc {
	return rateLimit(limiter, func(*gin.Context) string { return "global" }, false)
}

func LimitByIP(limiter ports.RateLimit) gin.HandlerFunc {
	return rateLimit(limiter, func(c *gin.Context) string { return c.ClientIP() }, true)
}

func LimitByUser(limiter ports.RateLimit) gin.HandlerFunc {
	return rateLimit(limiter, func(c *gin.Context) string { return c.GetString("userID") }, true)
}

func rateLimit(limiter ports.RateLimit, keyFrom func(*gin.Context) string, showHeaders bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFrom(c)
		if key == "" {
			response.Error(c, apperrors.E("middleware", "RateLimit", apperrors.KindConfig, errors.New("clave vacía")))
			return
		}

		result, err := limiter.Allow(c.Request.Context(), key)
		if err != nil {
			_ = c.Error(err)
			c.Next()
			return
		}

		if showHeaders {
			c.Header("X-RateLimit-Limit", strconv.Itoa(result.Limit))
			c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
			c.Header("X-RateLimit-Reset", seconds(result.ResetAfter))
		}

		if !result.Allowed {
			c.Header("Retry-After", seconds(result.RetryAfter))
			response.Error(c, apperrors.E("middleware", "RateLimit", apperrors.KindRateLimited, apperrors.ErrTooManyRequests))
			return
		}

		c.Next()
	}
}

func seconds(d time.Duration) string {
	return strconv.Itoa(int(math.Ceil(d.Seconds())))
}

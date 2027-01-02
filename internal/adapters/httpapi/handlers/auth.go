package handlers

import (
	"strings"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/services/auth"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	token ports.Token
	auth  *auth.AuthServices
}

func NewAuthHandler(token ports.Token, authService *auth.AuthServices) *AuthHandler {
	return &AuthHandler{
		token: token,
		auth:  authService,
	}
}

func (a *AuthHandler) Login(c *gin.Context) {
	username, pass, ok := c.Request.BasicAuth()
	if !ok {
		response.Error(c, apperrors.E("AuthHandler", "Login", apperrors.KindUnauthorized, apperrors.ErrInvalidBasicAuth))
		return
	}

	access, refresh, err := a.auth.Login(c.Request.Context(), username, pass)
	if err != nil {
		response.Error(c, apperrors.Wrap("AuthHandler", "Login", err))
		return
	}

	ttl, err := a.token.RemainingTTL(access)
	if err != nil {
		response.Error(c, apperrors.Wrap("AuthHandler", "Login", err))
		return
	}

	response.OK(c, tokenResponse{Access: access, Refresh: refresh, Expire: int(ttl.Seconds())})
}

func (a *AuthHandler) Refresh(c *gin.Context) {
	var result refreshRequest
	if err := c.ShouldBindJSON(&result); err != nil {
		response.Error(c, apperrors.E("AuthHandler", "Refresh", apperrors.KindInvalidInput, apperrors.ErrInvalidBody))
		return
	}

	access, refresh, err := a.auth.Refresh(c.Request.Context(), result.Refresh)
	if err != nil {
		response.Error(c, apperrors.Wrap("AuthHandler", "Refresh", err))
		return
	}

	ttl, err := a.token.RemainingTTL(access)
	if err != nil {
		response.Error(c, apperrors.Wrap("AuthHandler", "Refresh", err))
		return
	}

	response.OK(c, tokenResponse{Access: access, Refresh: refresh, Expire: int(ttl.Seconds())})
}

func (a *AuthHandler) Logout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		response.Error(c, apperrors.E("AuthHandler", "Logout", apperrors.KindUnauthorized, apperrors.ErrMissingToken))
		return
	}

	token, found := strings.CutPrefix(token, "Bearer")
	if !found {
		response.Error(c, apperrors.E("AuthHandler", "Logout", apperrors.KindUnauthorized, apperrors.ErrInvalidAuthHeader))
		return
	}

	if err := a.auth.Logout(c.Request.Context(), strings.TrimSpace(token)); err != nil {
		response.Error(c, apperrors.Wrap("AuthHandler", "Logout", err))
		return
	}

	response.NoContent(c)
}

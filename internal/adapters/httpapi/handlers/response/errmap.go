package response

import (
	"errors"
	"net/http"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	codeBadRequest      = "bad_request"
	codeUnauthorized    = "unauthorized"
	codeTokenExpired    = "token_expired"
	codeForbidden       = "forbidden"
	codeNotFound        = "not_found"
	codeConflict        = "conflict"
	codePayloadTooLarge = "payload_too_large"
	codeRateLimited     = "rate_limited"
	codeUpstreamError   = "upstream_error"
	codeTimeout         = "timeout"
	codeCanceled        = "request_canceled"
	codeInternal        = "internal_error"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Success bool      `json:"success"`
	Error   errorBody `json:"error"`
}

// Solo estos errores muestran su mensaje al cliente.
var publicErrors = []error{
	apperrors.ErrEmptyAnimeID,
	apperrors.ErrInvalidEpisode,
	apperrors.ErrInvalidPagination,
	apperrors.ErrPageNotFound,
	apperrors.ErrUserNotFound,
	apperrors.ErrUserExists,
	apperrors.ErrAdminProtected,
	apperrors.ErrInvalidCredentials,
	apperrors.ErrSessionRevoked,
	apperrors.ErrInvalidEmail,
	apperrors.ErrPasswordTooShort,
	apperrors.ErrPasswordTooLong,
	apperrors.ErrInvalidRole,
	apperrors.ErrRequiredField,
	apperrors.ErrFieldTooLong,
	apperrors.ErrMissingToken,
	apperrors.ErrInvalidAuthHeader,
	apperrors.ErrInvalidBasicAuth,
	apperrors.ErrInsufficientRole,
	apperrors.ErrInvalidBody,
}

// Error responde con el status que corresponde a err y corta la cadena de Gin.
func Error(c *gin.Context, err error) {
	// El error completo queda en el contexto para el middleware de logs.
	_ = c.Error(err)

	status, body := mapError(err)
	c.AbortWithStatusJSON(status, errorResponse{Error: body})
}

func mapError(err error) (int, errorBody) {
	var tooLarge *http.MaxBytesError

	switch {
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, errorBody{codePayloadTooLarge, "la petición es demasiado grande"}
	case errors.Is(err, jwt.ErrTokenExpired):
		return http.StatusUnauthorized, errorBody{codeTokenExpired, "el token ha expirado"}
	// Un token que ya no está en el store no es un 404.
	case errors.Is(err, apperrors.ErrTokenNotFound):
		return http.StatusUnauthorized, errorBody{codeUnauthorized, "no autorizado"}
	}

	switch apperrors.Classify(err) {
	case apperrors.KindInvalidInput:
		return http.StatusBadRequest, errorBody{codeBadRequest, message(err, "solicitud inválida")}
	case apperrors.KindUnauthorized, apperrors.KindJWT, apperrors.KindExpiration:
		return http.StatusUnauthorized, errorBody{codeUnauthorized, message(err, "no autorizado")}
	case apperrors.KindForbidden:
		return http.StatusForbidden, errorBody{codeForbidden, message(err, "no tienes permiso")}
	case apperrors.KindNotFound:
		return http.StatusNotFound, errorBody{codeNotFound, message(err, "recurso no encontrado")}
	case apperrors.KindConflict:
		return http.StatusConflict, errorBody{codeConflict, message(err, "el recurso ya existe")}
	case apperrors.KindRateLimited:
		return http.StatusTooManyRequests, errorBody{codeRateLimited, apperrors.ErrTooManyRequests.Error()}
	case apperrors.KindExternal:
		return http.StatusBadGateway, errorBody{codeUpstreamError, "falló un servicio externo"}
	case apperrors.KindTimeout:
		return http.StatusGatewayTimeout, errorBody{codeTimeout, "la petición tardó demasiado"}
	case apperrors.KindCancel:
		return http.StatusRequestTimeout, errorBody{codeCanceled, "la petición fue cancelada"}
	default:
		return http.StatusInternalServerError, errorBody{codeInternal, "error interno"}
	}
}

func message(err error, fallback string) string {
	for _, public := range publicErrors {
		if !errors.Is(err, public) {
			continue
		}

		// El error interno puede traer el nombre del campo.
		var appErr *apperrors.Error
		if errors.As(err, &appErr) && appErr.Err != nil {
			return appErr.Err.Error()
		}

		return public.Error()
	}

	return fallback
}

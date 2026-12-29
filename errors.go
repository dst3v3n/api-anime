// Errores públicos de api-anime. Se comparan con errors.Is de la librería
// estándar, por ejemplo: errors.Is(err, apianime.ErrUserExists).

package apianime

import (
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
)

// Error es el error tipado de la librería: servicio, operación, categoría y causa.
type Error = apperrors.Error

// Kind es la categoría de un error.
type Kind = apperrors.Kind

const (
	KindUnknown      = apperrors.KindUnknown
	KindNotFound     = apperrors.KindNotFound
	KindInvalidInput = apperrors.KindInvalidInput
	KindTimeout      = apperrors.KindTimeout
	KindRateLimited  = apperrors.KindRateLimited
	KindConfig       = apperrors.KindConfig
	KindExternal     = apperrors.KindExternal
	KindCancel       = apperrors.KindCancel
	KindJWT          = apperrors.KindJWT
	KindExpiration   = apperrors.KindExpiration
	KindConflict     = apperrors.KindConflict
	KindUnauthorized = apperrors.KindUnauthorized
	KindForbidden    = apperrors.KindForbidden
)

// Errores centinela. Se comparan con errors.Is.
var (
	ErrEmptyAnimeID      = apperrors.ErrEmptyAnimeID
	ErrInvalidEpisode    = apperrors.ErrInvalidEpisode
	ErrCacheMiss         = apperrors.ErrCacheMiss
	ErrInvalidCacheValue = apperrors.ErrInvalidCacheValue

	ErrTokenNotFound  = apperrors.ErrTokenNotFound
	ErrTokenReused    = apperrors.ErrTokenReused
	ErrSessionRevoked = apperrors.ErrSessionRevoked

	ErrInvalidPagination  = apperrors.ErrInvalidPagination
	ErrPageNotFound       = apperrors.ErrPageNotFound
	ErrUserNotFound       = apperrors.ErrUserNotFound
	ErrUserExists         = apperrors.ErrUserExists
	ErrAdminExists        = apperrors.ErrAdminExists
	ErrAdminProtected     = apperrors.ErrAdminProtected
	ErrInvalidCredentials = apperrors.ErrInvalidCredentials
	ErrInvalidHash        = apperrors.ErrInvalidHash
	ErrInvalidEmail       = apperrors.ErrInvalidEmail
	ErrPasswordTooShort   = apperrors.ErrPasswordTooShort
	ErrPasswordTooLong    = apperrors.ErrPasswordTooLong
	ErrInvalidRole        = apperrors.ErrInvalidRole
	ErrRequiredField      = apperrors.ErrRequiredField
	ErrFieldTooLong       = apperrors.ErrFieldTooLong
)

// E crea un Error clasificado.
func E(service, op string, kind Kind, err error) *Error {
	return apperrors.E(service, op, kind, err)
}

// Wrap clasifica un error si todavía no lo está y respeta los que ya son *Error.
func Wrap(service, op string, err error) error {
	return apperrors.Wrap(service, op, err)
}

// Classify devuelve la categoría de un error.
func Classify(err error) Kind {
	return apperrors.Classify(err)
}

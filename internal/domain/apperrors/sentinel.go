package apperrors

import (
	"context"
	stderrors "errors"
)

var (
	ErrEmptyAnimeID      = stderrors.New("anime id is empty")
	ErrInvalidEpisode    = stderrors.New("episode must be greater than zero")
	ErrCacheMiss         = stderrors.New("cache: key not found")
	ErrTokenNotFound     = stderrors.New("token no encontrado")
	ErrTokenReused       = stderrors.New("token de refresh ya utilizado")
	ErrSessionRevoked    = stderrors.New("sesión cerrada")
	ErrInvalidCacheValue = stderrors.New("cache: valor no serializable a JSON")

	ErrInvalidPagination  = stderrors.New("paginación inválida")
	ErrPageNotFound       = stderrors.New("la página no existe")
	ErrUserNotFound       = stderrors.New("usuario no encontrado")
	ErrUserExists         = stderrors.New("el usuario ya existe")
	ErrAdminExists        = stderrors.New("ya existe un administrador")
	ErrAdminProtected     = stderrors.New("el administrador no se puede eliminar")
	ErrInvalidCredentials = stderrors.New("credenciales inválidas")
	ErrInvalidHash        = stderrors.New("hash de contraseña inválido")
	ErrInvalidEmail       = stderrors.New("email inválido")
	ErrPasswordTooShort   = stderrors.New("la contraseña debe tener al menos 8 caracteres")
	ErrPasswordTooLong    = stderrors.New("la contraseña no puede superar 128 caracteres")
	ErrInvalidRole        = stderrors.New("rol inválido")
	ErrRequiredField      = stderrors.New("campo obligatorio vacío")
	ErrFieldTooLong       = stderrors.New("campo demasiado largo")

	ErrInvalidRateLimit = stderrors.New("límite de peticiones inválido")

	// Errores de la capa HTTP; no tienen alias en la raíz.
	ErrMissingToken      = stderrors.New("falta el token de acceso")
	ErrInvalidAuthHeader = stderrors.New("el header Authorization debe ser Bearer <token>")
	ErrInvalidBasicAuth  = stderrors.New("el header Authorization debe ser Basic con correo y contraseña")
	ErrInsufficientRole  = stderrors.New("no tienes permiso para esta acción")
	ErrTooManyRequests   = stderrors.New("demasiadas peticiones, intenta más tarde")
	ErrInvalidBody       = stderrors.New("el cuerpo de la petición es inválido")
)

func Classify(err error) Kind {
	var e *Error
	switch {
	case err == nil:
		return KindUnknown
	case stderrors.As(err, &e):
		return e.Kind
	case stderrors.Is(err, context.DeadlineExceeded):
		return KindTimeout
	case stderrors.Is(err, context.Canceled):
		return KindCancel
	default:
		return KindExternal
	}
}

func Wrap(service, op string, err error) error {
	if err == nil {
		return nil
	}
	var e *Error
	if stderrors.As(err, &e) {
		return err
	}
	return E(service, op, Classify(err), err)
}

package shared

import (
	"context"
	"errors"
	"net/http"

	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
)

func kindFromError(err error) apperrors.Kind {
	switch {
	case errors.Is(err, context.Canceled):
		return apperrors.KindCancel
	case errors.Is(err, context.DeadlineExceeded):
		return apperrors.KindTimeout
	default:
		return apperrors.KindExternal
	}
}

func kindFromStatus(code int) apperrors.Kind {
	switch code {
	case http.StatusNotFound:
		return apperrors.KindNotFound
	case http.StatusTooManyRequests:
		return apperrors.KindRateLimited
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return apperrors.KindTimeout
	default:
		return apperrors.KindExternal
	}
}

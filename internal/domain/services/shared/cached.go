package shared

import (
	"context"
	"errors"

	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

func Cached[T any](
	ctx context.Context,
	cache ports.CachePort,
	key string,
	load func(context.Context) (T, error),
) (T, error) {
	var hit T
	err := cache.Get(ctx, key, &hit)
	switch {
	case err == nil:
		return hit, nil
	case !errors.Is(err, apperrors.ErrCacheMiss):
		var zero T
		return zero, err
	}

	value, err := load(ctx)
	if err != nil {
		var zero T
		return zero, err
	}

	if err := cache.Set(ctx, key, value); err != nil {
		var zero T
		return zero, err
	}

	return value, nil
}

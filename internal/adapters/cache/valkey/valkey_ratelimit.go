package valkey

import (
	"context"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/valkey-io/valkey-go"
	"github.com/valkey-io/valkey-go/valkeylimiter"
)

type Limiter struct {
	client valkeylimiter.RateLimiterClient
	limit  int
}

func New(request int, window time.Duration, key string, clientValkey valkey.Client) (ports.RateLimit, error) {
	client, err := valkeylimiter.NewRateLimiter(valkeylimiter.RateLimiterOption{
		ClientBuilder: func(valkey.ClientOption) (valkey.Client, error) {
			return clientValkey, nil
		},
		Limit:     request,
		Window:    window,
		Burst:     request,
		Algorithm: valkeylimiter.AlgorithmGCRA,
		KeyPrefix: key,
	})
	if err != nil {
		return nil, apperrors.Wrap("valkeylimiter", "New", err)
	}

	return &Limiter{
		client: client,
		limit:  request,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) (dto.RateLimit, error) {
	result, err := l.client.Allow(ctx, key)
	if err != nil {
		return dto.RateLimit{}, apperrors.Wrap("valkeylimiter", "Allow", err)
	}

	retryAfter := result.RetryAfter
	resetAfter := result.ResetAfter

	if retryAfter < 0 {
		retryAfter = 0
	}

	if resetAfter < 0 {
		resetAfter = 0
	}

	return dto.RateLimit{
		Allowed:    result.Allowed,
		Remaining:  int(result.Remaining),
		RetryAfter: retryAfter,
		ResetAfter: resetAfter,
		Limit:      l.limit,
	}, nil
}

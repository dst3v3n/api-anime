package memory

import (
	"context"
	"sync"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"golang.org/x/time/rate"
)

type Limiter struct {
	mu      sync.Mutex
	clients map[string]*rate.Limiter
	limit   rate.Limit
	burst   int
}

func New(request int, window time.Duration) (ports.RateLimit, error) {
	if request <= 0 || window <= 0 {
		return nil, apperrors.E("MemoryRateLimit", "New", apperrors.KindConfig, apperrors.ErrInvalidRateLimit)
	}

	return &Limiter{
		clients: make(map[string]*rate.Limiter, 0),
		limit:   rate.Every(window / time.Duration(request)),
		burst:   request,
	}, nil
}

func (l *Limiter) Allow(ctx context.Context, key string) (dto.RateLimit, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	client, ok := l.clients[key]
	if !ok {
		client = rate.NewLimiter(l.limit, l.burst)
		l.clients[key] = client
	}

	allowed := client.Allow()
	tokens := client.Tokens()

	var retryAfter time.Duration
	if !allowed {
		retryAfter = l.refillTime(1 - tokens)
	}

	return dto.RateLimit{
		Allowed:    allowed,
		Limit:      l.burst,
		Remaining:  int(tokens),
		RetryAfter: retryAfter,
		ResetAfter: l.refillTime(float64(l.burst) - tokens),
	}, nil
}

func (l *Limiter) refillTime(tokens float64) time.Duration {
	return time.Duration(tokens / float64(l.limit) * float64(time.Second))
}

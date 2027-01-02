package ports

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
)

type RateLimit interface {
	Allow(ctx context.Context, key string) (dto.RateLimit, error)
}

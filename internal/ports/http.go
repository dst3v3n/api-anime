package ports

import (
	"context"

	"github.com/dst3v3n/api-anime/internal/domain/dto/httpdto"
)

type HTTPServer interface {
	Run(ctx context.Context) error
	Status(ctx context.Context) (httpdto.Health, error)
}

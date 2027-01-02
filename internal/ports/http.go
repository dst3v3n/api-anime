package ports

import (
	"context"
)

type HTTPServer interface {
	Run(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

package ports

import (
	"context"
	"time"
)

type Token interface {
	CreateToken(ctx context.Context, sub, rol string) (string, string, error)
	VerifyToken(token, typeToken string) (any, error)
	RefreshToken(ctx context.Context, token string) (string, string, error)
	RemainingTTL(token string) (time.Duration, error)
}

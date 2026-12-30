package ports

import (
	"context"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/dto"
)

type Token interface {
	CreateToken(ctx context.Context, sub, rol string) (string, string, error)
	VerifyToken(ctx context.Context, token, typeToken string) (*dto.CustomClaims, error)
	RefreshToken(ctx context.Context, token, rol string) (string, string, error)
	RemainingTTL(token string) (time.Duration, error)
	RevokeSession(ctx context.Context, token string) error
	RevokeUserSession(ctx context.Context, ID string) error
}

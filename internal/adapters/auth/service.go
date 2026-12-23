package auth

import (
	"context"
	"time"

	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

const (
	statusActive = "active"
	statusUsed   = "used"
)

type JWTService struct {
	store ports.StorageToken
}

func NewJWTService(store ports.StorageToken) ports.Token {
	return &JWTService{store: store}
}

func (s *JWTService) CreateToken(ctx context.Context, sub, rol string) (string, string, error) {
	const op = "CreateToken"

	resp, err := generateToken(sub, rol)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if err := s.store.SetToken(ctx, resp.jti, statusActive); err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return resp.access, resp.refresh, nil
}

func (s *JWTService) VerifyToken(token, typeToken string) (any, error) {
	return verifyToken(token, typeToken)
}

func (s *JWTService) RefreshToken(ctx context.Context, token string) (string, string, error) {
	const op = "RefreshToken"

	claims, err := verifyToken(token, tokenTypeRefresh)
	if err != nil {
		return "", "", err
	}

	status, err := s.store.GetToken(ctx, claims.ID)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if status != statusActive {
		return "", "", apperrors.E("auth", op, apperrors.KindJWT, apperrors.ErrTokenReused)
	}

	resp, err := generateToken(claims.Subject, claims.Rol)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if err := s.store.SetToken(ctx, resp.jti, statusActive); err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if err := s.store.UpdateToken(ctx, claims.ID, statusUsed); err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return resp.access, resp.refresh, nil
}

func (s *JWTService) RemainingTTL(token string) (time.Duration, error) {
	claims, err := verifyToken(token, tokenTypeAccess)
	if err != nil {
		return 0, err
	}

	return time.Until(claims.ExpiresAt.Time), nil
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
	"github.com/google/uuid"
)

const (
	statusActive  = "active"
	statusUsed    = "used"
	statusRevoked = "revoked"
)

type JWTService struct {
	store ports.StorageToken
}

func NewJWTService(store ports.StorageToken) ports.Token {
	return &JWTService{store: store}
}

func (s *JWTService) CreateToken(ctx context.Context, sub, rol string) (string, string, error) {
	const op = "CreateToken"
	sid := uuid.NewString()

	resp, err := generateToken(sub, rol, sid)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if err := s.store.SetToken(ctx, resp.Jti, statusActive); err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return resp.Access, resp.Refresh, nil
}

func (s *JWTService) VerifyToken(ctx context.Context, token, typeToken string) (*dto.CustomClaims, error) {
	const op = "VerifyToken"

	claims, err := verifyToken(token, typeToken)
	if err != nil {
		return nil, apperrors.Wrap("auth", op, err)
	}

	_, err = s.store.GetToken(ctx, claims.Sid)
	if err == nil {
		return nil, apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrSessionRevoked)
	}

	if !errors.Is(err, apperrors.ErrTokenNotFound) {
		return nil, apperrors.Wrap("auth", op, err)
	}

	key := fmt.Sprintf("user:%s", claims.Subject)
	date, err := s.store.GetToken(ctx, key)
	if errors.Is(err, apperrors.ErrTokenNotFound) {
		return claims, nil
	}

	if err != nil {
		return nil, apperrors.Wrap("auth", op, err)
	}

	dateInt, err := strconv.ParseInt(date, 10, 64)
	if err != nil {
		return nil, apperrors.Wrap("auth", op, err)
	}

	tm := time.Unix(dateInt, 0)

	if tm.After(claims.IssuedAt.Time) || tm.Equal(claims.IssuedAt.Time) {
		return nil, apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrSessionRevoked)
	}

	return claims, nil
}

func (s *JWTService) RefreshToken(ctx context.Context, token, rol string) (string, string, error) {
	const op = "RefreshToken"

	claims, err := verifyToken(token, tokenTypeRefresh)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	status, err := s.store.UseToken(ctx, claims.ID)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if status != statusActive {
		err = s.store.SetToken(ctx, claims.Sid, statusRevoked)
		if err != nil {
			return "", "", apperrors.Wrap("auth", op, err)
		}

		return "", "", apperrors.E("auth", op, apperrors.KindJWT, apperrors.ErrTokenReused)
	}

	resp, err := generateToken(claims.Subject, rol, claims.Sid)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if err := s.store.SetToken(ctx, resp.Jti, statusActive); err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return resp.Access, resp.Refresh, nil
}

func (s *JWTService) RemainingTTL(token string) (time.Duration, error) {
	claims, err := verifyToken(token, tokenTypeAccess)
	if err != nil {
		return 0, apperrors.Wrap("auth", "RemainingTTL", err)
	}

	return time.Until(claims.ExpiresAt.Time), nil
}

func (s *JWTService) RevokeSession(ctx context.Context, token string) error {
	const op = "RevokeSession"
	claims, err := verifyToken(token, tokenTypeAccess)
	if err != nil {
		return apperrors.Wrap("auth", op, err)
	}

	err = s.store.SetToken(ctx, claims.Sid, statusRevoked)
	if err != nil {
		return apperrors.Wrap("auth", op, err)
	}

	return nil
}

func (s *JWTService) RevokeUserSession(ctx context.Context, ID string) error {
	const op = "RevokeUserSession"

	key := fmt.Sprintf("user:%s", ID)
	now := time.Now().Unix()

	err := s.store.SetToken(ctx, key, strconv.FormatInt(now, 10))
	if err != nil {
		return apperrors.Wrap("auth", op, err)
	}

	return nil
}

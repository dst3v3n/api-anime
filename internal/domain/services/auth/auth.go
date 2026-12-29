package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type AuthServices struct {
	sql       ports.SQLPort
	passHas   ports.PasswordHasher
	token     ports.Token
	dummyHash string // se verifica cuando el email no existe, para tardar lo mismo
}

func NewAuthServices(sql ports.SQLPort, passHas ports.PasswordHasher, token ports.Token) (*AuthServices, error) {
	dummyHash, err := passHas.Hash("contraseña-de-relleno")
	if err != nil {
		return nil, apperrors.Wrap("auth", "NewAuthServices", err)
	}

	return &AuthServices{
		sql:       sql,
		passHas:   passHas,
		token:     token,
		dummyHash: dummyHash,
	}, nil
}

func (a *AuthServices) Login(ctx context.Context, email, password string) (string, string, error) {
	const op = "Login"

	// normalización
	email = strings.ToLower(strings.TrimSpace(email))

	// Busqueda SQL
	if email == "" {
		return "", "", apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrInvalidCredentials)
	}

	result, err := a.sql.FindByEmail(ctx, email)
	if errors.Is(err, apperrors.ErrUserNotFound) {
		// El resultado no importa: solo iguala el tiempo de respuesta.
		_, _ = a.passHas.Verify(password, a.dummyHash)
		return "", "", apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrInvalidCredentials)
	}
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	isPassword, err := a.passHas.Verify(password, result.PasswordHash)
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	if !isPassword {
		return "", "", apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrInvalidCredentials)
	}

	access, refresh, err := a.token.CreateToken(ctx, result.ID, string(result.Role))
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return access, refresh, nil
}

func (a *AuthServices) Refresh(ctx context.Context, token string) (string, string, error) {
	const op = "Refresh"

	claims, err := a.token.VerifyToken(ctx, token, "refresh")
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	result, err := a.sql.FindByID(ctx, claims.Subject)
	if errors.Is(err, apperrors.ErrUserNotFound) {
		return "", "", apperrors.E("auth", op, apperrors.KindUnauthorized, apperrors.ErrInvalidCredentials)
	}
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	access, refresh, err := a.token.RefreshToken(ctx, token, string(result.Role))
	if err != nil {
		return "", "", apperrors.Wrap("auth", op, err)
	}

	return access, refresh, nil
}

func (a *AuthServices) Logout(ctx context.Context, token string) error {
	return apperrors.Wrap("auth", "Logout", a.token.RevokeSession(ctx, token))
}

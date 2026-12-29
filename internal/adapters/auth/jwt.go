package auth

import (
	"errors"
	"time"

	"github.com/dst3v3n/api-anime/internal/config"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	issuer   = "api-anime"
	tokenTTL = 15 * time.Minute

	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

func generateToken(sub, rol, sid string) (dto.ResponseToken, error) {
	response := dto.ResponseToken{}
	secretKey, err := config.GoJWTSecret()
	if err != nil {
		return response, apperrors.Wrap("auth", "generateToken", err)
	}

	// Access
	now := time.Now()
	claims := dto.CustomClaims{
		Rol:  rol,
		Type: tokenTypeAccess,
		Sid:  sid,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   sub,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
			ID:        uuid.NewString(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	response.Access, err = token.SignedString([]byte(secretKey))
	if err != nil {
		return response, apperrors.E("auth", "generateToken", apperrors.KindJWT, err)
	}

	// Refresh
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(24 * time.Hour))
	claims.Type = tokenTypeRefresh
	claims.ID = uuid.NewString()
	response.Jti = claims.ID

	tokenRefresh := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	response.Refresh, err = tokenRefresh.SignedString([]byte(secretKey))
	if err != nil {
		return response, apperrors.E("auth", "generateToken", apperrors.KindJWT, err)
	}

	return response, err
}

func verifyToken(tokenString, typeToken string) (*dto.CustomClaims, error) {
	claims := &dto.CustomClaims{}
	if tokenString == "" {
		return claims, apperrors.E("auth", "VerifyToken", apperrors.KindJWT, errors.New("no hay token"))
	}

	secretKey, err := config.GoJWTSecret()
	if err != nil {
		return claims, apperrors.Wrap("auth", "VerifyToken", err)
	}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if claims.Type != typeToken {
			return nil, apperrors.E("auth", "VerifyToken", apperrors.KindJWT, errors.New("token incorrecto"))
		}

		return []byte(secretKey), err
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return claims, apperrors.E("auth", "VerifyToken", apperrors.KindJWT, err)
	}

	if !token.Valid {
		return claims, apperrors.E("auth", "VerifyToken", apperrors.KindJWT, errors.New("token invalido"))
	}

	return claims, nil
}

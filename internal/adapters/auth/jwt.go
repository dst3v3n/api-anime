package auth

import (
	"errors"
	"time"

	"github.com/dst3v3n/api-anime/internal/config"
	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	issuer   = "api-anime"
	tokenTTL = 15 * time.Minute

	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

type customClaims struct {
	Rol  string `json:"rol"`
	Type string `json:"type"`
	jwt.RegisteredClaims
}

type responseToken struct {
	access  string
	refresh string
	jti     string
}

func generateToken(sub, rol string) (responseToken, error) {
	response := responseToken{}
	secretKey, err := config.GoJWTSecret()
	if err != nil {
		return response, err
	}

	// Access
	now := time.Now()
	claims := customClaims{
		Rol:  rol,
		Type: tokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   sub,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
			ID:        uuid.NewString(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	response.access, err = token.SignedString([]byte(secretKey))
	if err != nil {
		return response, apperrors.E("auth", "generateToken", apperrors.KindJWT, err)
	}

	// Refresh
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(24 * time.Hour))
	claims.Type = tokenTypeRefresh
	claims.ID = uuid.NewString()
	response.jti = claims.ID

	tokenRefresh := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	response.refresh, err = tokenRefresh.SignedString([]byte(secretKey))
	if err != nil {
		return response, apperrors.E("auth", "generateToken", apperrors.KindJWT, err)
	}

	return response, err
}

func verifyToken(tokenString, typeToken string) (*customClaims, error) {
	claims := &customClaims{}
	if tokenString == "" {
		return claims, apperrors.E("auth", "VerifyToken", apperrors.KindJWT, errors.New("no hay token"))
	}

	secretKey, err := config.GoJWTSecret()
	if err != nil {
		return claims, err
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

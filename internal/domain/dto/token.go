package dto

import "github.com/golang-jwt/jwt/v5"

type CustomClaims struct {
	Rol  string `json:"rol"`
	Type string `json:"type"`
	Sid  string `json:"sid"`
	jwt.RegisteredClaims
}

type ResponseToken struct {
	Access  string
	Refresh string
	Jti     string
}

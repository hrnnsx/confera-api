package middleware

import "github.com/golang-jwt/jwt/v5"

type AccessTokenClaims struct {
	jwt.RegisteredClaims
	UserRole string `json:"user_role"`
}

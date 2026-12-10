package token

import "github.com/golang-jwt/jwt/v5"

type AccessTokenClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

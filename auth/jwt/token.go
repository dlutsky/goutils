package jwt

import (
	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwtlib.RegisteredClaims
	Attrs map[string]interface{} `json:"attrs,omitempty"`
}

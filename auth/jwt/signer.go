package jwt

import (
	jwtlib "github.com/golang-jwt/jwt/v5"
)

type SigningMethod int

const (
	SigningMethodHS256 SigningMethod = 0
	SigningMethodHS384 SigningMethod = 1
	SigningMethodHS512 SigningMethod = 2
	SigningMethodRS256 SigningMethod = 3
	SigningMethodRS384 SigningMethod = 4
	SigningMethodRS512 SigningMethod = 5
)

func NewSigner(method SigningMethod, secretKey []byte) *Signer {
	var signMethod jwtlib.SigningMethod
	switch method {
	case SigningMethodHS256:
		signMethod = jwtlib.SigningMethodHS256
	case SigningMethodHS384:
		signMethod = jwtlib.SigningMethodHS384
	case SigningMethodHS512:
		signMethod = jwtlib.SigningMethodHS512
	case SigningMethodRS256:
		signMethod = jwtlib.SigningMethodRS256
	case SigningMethodRS384:
		signMethod = jwtlib.SigningMethodRS384
	case SigningMethodRS512:
		signMethod = jwtlib.SigningMethodRS512
	default:
		signMethod = jwtlib.SigningMethodHS256
	}
	return &Signer{
		method:    signMethod,
		secretKey: secretKey,
	}
}

type Signer struct {
	secretKey []byte // HMAC secret key
	method    jwtlib.SigningMethod
}

func (s *Signer) Sign(claims Claims) (string, error) {
	token := jwtlib.NewWithClaims(s.method, claims)
	// token.Header["kid"]
	return token.SignedString(s.secretKey)
}

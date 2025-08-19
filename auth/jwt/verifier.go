package jwt

import (
	"errors"
	"fmt"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

func NewVerifier(secretKey []byte) *Verifier {
	return &Verifier{
		secretKey: secretKey,
	}
}

type Verifier struct {
	secretKey     []byte // HMAC secret key
	parserOptions []jwtlib.ParserOption
}

func (v *Verifier) WithAudience(aud string) *Verifier {
	v.parserOptions = append(v.parserOptions, jwtlib.WithAudience(aud))
	return v
}

func (v *Verifier) WithIssuer(iss string) *Verifier {
	v.parserOptions = append(v.parserOptions, jwtlib.WithIssuer(iss))
	return v
}

func (v *Verifier) Verify(tokenString string) (*Claims, error) {
	parser := jwtlib.NewParser(v.parserOptions...)
	token, err := parser.ParseWithClaims(tokenString, &Claims{}, func(t *jwtlib.Token) (interface{}, error) {
		return v.secretKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid claims or token")
	}

	return claims, nil
}

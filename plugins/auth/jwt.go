package auth

import (
	"crypto/rsa"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

// jwtParser keeps two behaviours that golang-jwt/jwt/v5 turns off by default:
// tokens issued in the future are rejected, and padded base64 is accepted.
var jwtParser = jwt.NewParser(jwt.WithIssuedAt(), jwt.WithPaddingAllowed())

// parseJWT reads the token from the Authorization header and verifies it
// against publicKey. Only RSA (RS256, RS384, RS512) signatures are accepted.
func parseJWT(req *http.Request, publicKey *rsa.PublicKey) (*jwt.Token, error) {
	return request.ParseFromRequest(req, request.AuthorizationHeaderExtractor, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		if publicKey == nil {
			return nil, fmt.Errorf("No Public Key Registered")
		}
		return publicKey, nil
	}, request.WithParser(jwtParser))
}

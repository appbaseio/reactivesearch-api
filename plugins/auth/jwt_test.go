package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

func TestParseJWT(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	sign := func(method jwt.SigningMethod, signingKey interface{}, claims jwt.MapClaims) string {
		t.Helper()
		token, err := jwt.NewWithClaims(method, claims).SignedString(signingKey)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	pad := func(token string) string {
		parts := strings.Split(token, ".")
		for i, part := range parts {
			parts[i] = part + strings.Repeat("=", (4-len(part)%4)%4)
		}
		return strings.Join(parts, ".")
	}
	in := func(d time.Duration) int64 { return time.Now().Add(d).Unix() }

	valid := sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor", "iat": in(-time.Minute), "exp": in(time.Hour)})
	parts := strings.Split(valid, ".")
	forged := strings.Split(sign(jwt.SigningMethodRS256, otherKey, jwt.MapClaims{"role": "admin"}), ".")

	tests := []struct {
		name      string
		header    string
		publicKey *rsa.PublicKey
		wantErr   bool
	}{
		{"valid RS256", "Bearer " + valid, &key.PublicKey, false},
		{"valid without Bearer prefix", valid, &key.PublicKey, false},
		{"valid RS512", "Bearer " + sign(jwt.SigningMethodRS512, key, jwt.MapClaims{"role": "editor"}), &key.PublicKey, false},
		{"no time claims", "Bearer " + sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor"}), &key.PublicKey, false},
		{"padded base64", "Bearer " + pad(valid), &key.PublicKey, false},
		{"any audience", "Bearer " + sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor", "aud": []string{"a", "b"}}), &key.PublicKey, false},
		{"expired", "Bearer " + sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor", "exp": in(-time.Hour)}), &key.PublicKey, true},
		{"not valid yet", "Bearer " + sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor", "nbf": in(time.Hour)}), &key.PublicKey, true},
		{"issued in the future", "Bearer " + sign(jwt.SigningMethodRS256, key, jwt.MapClaims{"role": "editor", "iat": in(time.Hour)}), &key.PublicKey, true},
		{"signed by another key", "Bearer " + sign(jwt.SigningMethodRS256, otherKey, jwt.MapClaims{"role": "editor"}), &key.PublicKey, true},
		{"claims swapped", "Bearer " + strings.Join([]string{parts[0], forged[1], parts[2]}, "."), &key.PublicKey, true},
		{"alg none", "Bearer " + sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"role": "admin"}), &key.PublicKey, true},
		{"HS256", "Bearer " + sign(jwt.SigningMethodHS256, []byte("secret"), jwt.MapClaims{"role": "admin"}), &key.PublicKey, true},
		{"no public key registered", "Bearer " + valid, nil, true},
		{"malformed", "Bearer not-a-token", &key.PublicKey, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tt.header)
			token, err := parseJWT(req, tt.publicKey)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected the token to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected the token to be accepted: %v", err)
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok || !token.Valid || claims["role"] != "editor" {
				t.Fatalf("unexpected token: valid=%v claims=%v", token.Valid, token.Claims)
			}
		})
	}

	t.Run("no Authorization header", func(t *testing.T) {
		_, err := parseJWT(httptest.NewRequest(http.MethodGet, "/", nil), &key.PublicKey)
		if err != request.ErrNoTokenInRequest {
			t.Fatalf("got %v, want ErrNoTokenInRequest", err)
		}
	})
}

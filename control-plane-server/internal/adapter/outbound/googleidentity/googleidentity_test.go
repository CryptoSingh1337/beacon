package googleidentity

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const clientId = "client-123.apps.googleusercontent.com"

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating key: %v", err)
	}
	return key
}

func sign(t *testing.T, key *rsa.PrivateKey, override jwt.MapClaims) string {
	t.Helper()
	claims := jwt.MapClaims{
		"iss":            issuer,
		"aud":            clientId,
		"sub":            "google-123",
		"iat":            time.Now().Unix(),
		"exp":            time.Now().Add(time.Hour).Unix(),
		"email":          "alice@example.com",
		"email_verified": true,
		"name":           "Alice",
		"picture":        "https://example.com/alice.png",
	}
	maps.Copy(claims, override)
	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	return token
}

func newVerifier(key *rsa.PrivateKey) *Verifier {
	return newWithKeySet(&oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, clientId)
}

func TestVerify(t *testing.T) {
	key := newKey(t)
	for _, iss := range []string{issuer, "accounts.google.com"} {
		t.Run(iss, func(t *testing.T) {
			identity, err := newVerifier(key).Verify(context.Background(), sign(t, key, jwt.MapClaims{"iss": iss}))
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			want := domain.ExternalIdentity{
				Provider:      domain.GOOGLE,
				Subject:       "google-123",
				Email:         "alice@example.com",
				EmailVerified: true,
				Name:          "Alice",
				Picture:       "https://example.com/alice.png",
			}
			if identity != want {
				t.Fatalf("identity = %+v, want %+v", identity, want)
			}
		})
	}
}

func TestVerify_Rejects(t *testing.T) {
	key := newKey(t)
	tests := []struct {
		name  string
		token string
	}{
		{"wrong audience", sign(t, key, jwt.MapClaims{"aud": "someone-else"})},
		{"wrong issuer", sign(t, key, jwt.MapClaims{"iss": "https://evil.example.com"})},
		{"expired", sign(t, key, jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()})},
		{"other signing key", sign(t, newKey(t), nil)},
		{"malformed", "not-a-jwt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newVerifier(key).Verify(context.Background(), tt.token)
			if !errors.Is(err, domain.ErrInvalidToken) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
			}
		})
	}
}

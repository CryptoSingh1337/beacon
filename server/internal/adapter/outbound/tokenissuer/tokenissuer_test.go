package tokenissuer

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

func testConfig() Config {
	return Config{
		Issuer:              "beacon",
		Audience:            "localhost",
		AccessSecret:        []byte("access-secret"),
		AccessTTL:           time.Hour,
		RefreshSecret:       []byte("refresh-secret"),
		RefreshTTL:          24 * time.Hour,
		VerificationSecret:  []byte("verification-secret"),
		VerificationTTL:     24 * time.Hour,
		PasswordResetSecret: []byte("password-reset-secret"),
		PasswordResetTTL:    30 * time.Minute,
	}
}

func TestIssue_RoundTrip(t *testing.T) {
	issuer := New(testConfig())
	access, refresh, err := issuer.Issue(42, 3)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if id, version, err := issuer.ParseAccessToken(access); err != nil || id != 42 || version != 3 {
		t.Fatalf("ParseAccessToken = %d, %d, %v, want 42 and version 3", id, version, err)
	}
	if id, version, err := issuer.ParseRefreshToken(refresh); err != nil || id != 42 || version != 3 {
		t.Fatalf("ParseRefreshToken = %d, %d, %v, want 42 and version 3", id, version, err)
	}
}

func TestIssue_UniqueTokens(t *testing.T) {
	issuer := New(testConfig())
	first, _, _ := issuer.Issue(42, 1)
	second, _, _ := issuer.Issue(42, 1)
	if first == second {
		t.Fatal("two tokens issued in the same second are identical, want distinct jti")
	}
}

func TestParse_Rejects(t *testing.T) {
	sameSecret := testConfig()
	sameSecret.RefreshSecret = sameSecret.AccessSecret
	otherSecret := testConfig()
	otherSecret.AccessSecret = []byte("other-access-secret")
	otherSecret.RefreshSecret = []byte("other-refresh-secret")
	otherAudience := testConfig()
	otherAudience.Audience = "example.com"
	otherIssuer := testConfig()
	otherIssuer.Issuer = "someone-else"

	tests := []struct {
		name   string
		signer Config
		parser Config
		parse  func(i *Issuer, access, refresh string) error
	}{
		{"access used as refresh", sameSecret, sameSecret, func(i *Issuer, access, _ string) error {
			_, _, err := i.ParseRefreshToken(access)
			return err
		}},
		{"refresh used as access", sameSecret, sameSecret, func(i *Issuer, _, refresh string) error {
			_, _, err := i.ParseAccessToken(refresh)
			return err
		}},
		{"wrong access secret", testConfig(), otherSecret, func(i *Issuer, access, _ string) error {
			_, _, err := i.ParseAccessToken(access)
			return err
		}},
		{"wrong refresh secret", testConfig(), otherSecret, func(i *Issuer, _, refresh string) error {
			_, _, err := i.ParseRefreshToken(refresh)
			return err
		}},
		{"wrong audience", otherAudience, testConfig(), func(i *Issuer, access, _ string) error {
			_, _, err := i.ParseAccessToken(access)
			return err
		}},
		{"wrong issuer", otherIssuer, testConfig(), func(i *Issuer, access, _ string) error {
			_, _, err := i.ParseAccessToken(access)
			return err
		}},
		{"tampered subject", testConfig(), testConfig(), func(i *Issuer, access, _ string) error {
			parts := strings.Split(access, ".")
			payload, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err != nil {
				return err
			}
			payload = []byte(strings.Replace(string(payload), `"sub":"42"`, `"sub":"1"`, 1))
			parts[1] = base64.RawURLEncoding.EncodeToString(payload)
			_, _, err = i.ParseAccessToken(strings.Join(parts, "."))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access, refresh, err := New(tt.signer).Issue(42, 1)
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			if err := tt.parse(New(tt.parser), access, refresh); !errors.Is(err, domain.ErrInvalidToken) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
			}
		})
	}
}

func TestParse_Expired(t *testing.T) {
	signer := New(testConfig())
	signer.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	access, _, err := signer.Issue(42, 1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if _, _, err := New(testConfig()).ParseAccessToken(access); !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
	}
}

func TestIssueVerificationToken_RoundTrip(t *testing.T) {
	issuer := New(testConfig())
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	issuer.now = func() time.Time { return now }

	token, expiresAt, err := issuer.IssueVerificationToken("alice@example.com")
	if err != nil {
		t.Fatalf("IssueVerificationToken: %v", err)
	}
	if !expiresAt.Equal(now.Add(24 * time.Hour)) {
		t.Fatalf("expires at = %v, want %v", expiresAt, now.Add(24*time.Hour))
	}
	if email, err := issuer.ParseVerificationToken(token); err != nil || email != "alice@example.com" {
		t.Fatalf("ParseVerificationToken = %q, %v, want alice@example.com", email, err)
	}
}

func TestParseVerificationToken_Rejects(t *testing.T) {
	sameSecret := testConfig()
	sameSecret.VerificationSecret = sameSecret.AccessSecret
	issuer := New(sameSecret)
	access, _, err := issuer.Issue(42, 1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	verification, _, err := issuer.IssueVerificationToken("alice@example.com")
	if err != nil {
		t.Fatalf("IssueVerificationToken: %v", err)
	}
	expiredSigner := New(sameSecret)
	expiredSigner.now = func() time.Time { return time.Now().Add(-25 * time.Hour) }
	expired, _, err := expiredSigner.IssueVerificationToken("alice@example.com")
	if err != nil {
		t.Fatalf("IssueVerificationToken: %v", err)
	}

	tests := []struct {
		name  string
		parse func() error
	}{
		{"access used as verification", func() error {
			_, err := issuer.ParseVerificationToken(access)
			return err
		}},
		{"verification used as access", func() error {
			_, _, err := issuer.ParseAccessToken(verification)
			return err
		}},
		{"expired", func() error {
			_, err := issuer.ParseVerificationToken(expired)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.parse(); !errors.Is(err, domain.ErrInvalidToken) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
			}
		})
	}
}

func TestIssuePasswordResetToken_RoundTrip(t *testing.T) {
	issuer := New(testConfig())
	token, err := issuer.IssuePasswordResetToken(42, 3)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
	}
	if id, version, err := issuer.ParsePasswordResetToken(token); err != nil || id != 42 || version != 3 {
		t.Fatalf("ParsePasswordResetToken = %d, %d, %v, want 42 and version 3", id, version, err)
	}
}

func TestParsePasswordResetToken_Rejects(t *testing.T) {
	sameSecret := testConfig()
	sameSecret.PasswordResetSecret = sameSecret.AccessSecret
	issuer := New(sameSecret)
	access, _, err := issuer.Issue(42, 1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	reset, err := issuer.IssuePasswordResetToken(42, 1)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
	}
	expiredSigner := New(sameSecret)
	expiredSigner.now = func() time.Time { return time.Now().Add(-time.Hour) }
	expired, err := expiredSigner.IssuePasswordResetToken(42, 1)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
	}

	tests := []struct {
		name  string
		parse func() error
	}{
		{"access used as password reset", func() error {
			_, _, err := issuer.ParsePasswordResetToken(access)
			return err
		}},
		{"password reset used as access", func() error {
			_, _, err := issuer.ParseAccessToken(reset)
			return err
		}},
		{"expired", func() error {
			_, _, err := issuer.ParsePasswordResetToken(expired)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.parse(); !errors.Is(err, domain.ErrInvalidToken) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
			}
		})
	}
}

func TestParse_AlgNone(t *testing.T) {
	cfg := testConfig()
	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims{
		TokenType: accessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "42",
			Issuer:    cfg.Issuer,
			Audience:  jwt.ClaimStrings{cfg.Audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	if _, _, err := New(cfg).ParseAccessToken(token); !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
	}
}

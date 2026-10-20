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
		Issuer:               "beacon",
		Audience:             "localhost",
		AccessSecrets:        []string{"access-secret"},
		AccessTTL:            time.Hour,
		RefreshSecrets:       []string{"refresh-secret"},
		RefreshTTL:           24 * time.Hour,
		VerificationSecrets:  []string{"verification-secret"},
		VerificationTTL:      24 * time.Hour,
		PasswordResetSecrets: []string{"password-reset-secret"},
		PasswordResetTTL:     30 * time.Minute,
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
	reset, err := issuer.IssuePasswordResetToken(42, 3)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
	}
	if id, version, err := issuer.ParsePasswordResetToken(reset); err != nil || id != 42 || version != 3 {
		t.Fatalf("ParsePasswordResetToken = %d, %d, %v, want 42 and version 3", id, version, err)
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
	sameSecret.RefreshSecrets = sameSecret.AccessSecrets
	otherSecret := testConfig()
	otherSecret.AccessSecrets = []string{"other-access-secret"}
	otherSecret.RefreshSecrets = []string{"other-refresh-secret"}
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

func TestParseEmailedToken_Rejects(t *testing.T) {
	sameSecret := testConfig()
	sameSecret.VerificationSecrets = sameSecret.AccessSecrets
	sameSecret.PasswordResetSecrets = sameSecret.AccessSecrets
	issuer := New(sameSecret)
	access, _, err := issuer.Issue(42, 1)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	verification, _, err := issuer.IssueVerificationToken("alice@example.com")
	if err != nil {
		t.Fatalf("IssueVerificationToken: %v", err)
	}
	reset, err := issuer.IssuePasswordResetToken(42, 1)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
	}
	expiredSigner := New(sameSecret)
	expiredSigner.now = func() time.Time { return time.Now().Add(-25 * time.Hour) }
	expiredVerification, _, err := expiredSigner.IssueVerificationToken("alice@example.com")
	if err != nil {
		t.Fatalf("IssueVerificationToken: %v", err)
	}
	expiredReset, err := expiredSigner.IssuePasswordResetToken(42, 1)
	if err != nil {
		t.Fatalf("IssuePasswordResetToken: %v", err)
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
		{"expired verification", func() error {
			_, err := issuer.ParseVerificationToken(expiredVerification)
			return err
		}},
		{"access used as password reset", func() error {
			_, _, err := issuer.ParsePasswordResetToken(access)
			return err
		}},
		{"password reset used as access", func() error {
			_, _, err := issuer.ParseAccessToken(reset)
			return err
		}},
		{"expired password reset", func() error {
			_, _, err := issuer.ParsePasswordResetToken(expiredReset)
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

func TestRotation(t *testing.T) {
	withAccessSecrets := func(secrets ...string) *Issuer {
		cfg := testConfig()
		cfg.AccessSecrets = secrets
		return New(cfg)
	}
	issue := func(issuer *Issuer) string {
		access, _, err := issuer.Issue(42, 1)
		if err != nil {
			t.Fatalf("Issue: %v", err)
		}
		return access
	}
	signWithKid := func(kid string) string {
		cfg := testConfig()
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
			TokenType: accessTokenType,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "42",
				Issuer:    cfg.Issuer,
				Audience:  jwt.ClaimStrings{cfg.Audience},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})
		if kid != "" {
			token.Header["kid"] = kid
		}
		signed, err := token.SignedString([]byte("old-secret"))
		if err != nil {
			t.Fatalf("signing: %v", err)
		}
		return signed
	}
	kidOf := func(token string) any {
		parsed, _, err := jwt.NewParser().ParseUnverified(token, &claims{})
		if err != nil {
			t.Fatalf("ParseUnverified: %v", err)
		}
		return parsed.Header["kid"]
	}

	oldAccess := issue(withAccessSecrets("old-secret"))
	newAccess := issue(withAccessSecrets("new-secret", "old-secret"))
	if kidOf(newAccess) != newTokenKind([]string{"new-secret"}, 0).kid || kidOf(newAccess) == kidOf(oldAccess) {
		t.Fatalf("kid = %v, want the first secret's kid, not the old token's %v", kidOf(newAccess), kidOf(oldAccess))
	}

	tests := []struct {
		name   string
		token  string
		parser *Issuer
		want   error
	}{
		{"old token after the new secret is added", oldAccess, withAccessSecrets("new-secret", "old-secret"), nil},
		{"new token", newAccess, withAccessSecrets("new-secret", "old-secret"), nil},
		{"new token after the old secret is dropped", newAccess, withAccessSecrets("new-secret"), nil},
		{"old token after the old secret is dropped", oldAccess, withAccessSecrets("new-secret"), domain.ErrInvalidToken},
		{"token without kid", signWithKid(""), withAccessSecrets("old-secret"), domain.ErrInvalidToken},
		{"token with unknown kid", signWithKid("unknown"), withAccessSecrets("old-secret"), domain.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := tt.parser.ParseAccessToken(tt.token); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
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

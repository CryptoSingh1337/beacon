package tokenissuer

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	accessTokenType        = "access"
	refreshTokenType       = "refresh"
	verificationTokenType  = "email_verification"
	passwordResetTokenType = "password_reset"
	mfaTokenType           = "mfa"
)

var errUnknownSigningKey = errors.New("unknown signing key")

type Config struct {
	Issuer               string
	Audience             string
	AccessSecrets        []string
	AccessTTL            time.Duration
	RefreshSecrets       []string
	RefreshTTL           time.Duration
	VerificationSecrets  []string
	VerificationTTL      time.Duration
	PasswordResetSecrets []string
	PasswordResetTTL     time.Duration
	MfaSecrets           []string
	MfaTTL               time.Duration
}

type claims struct {
	TokenType string `json:"token_type"`
	Email     string `json:"email,omitempty"`
	Version   uint64 `json:"version,omitempty"`
	jwt.RegisteredClaims
}

type tokenKind struct {
	ttl     time.Duration
	kid     string
	secrets map[string][]byte
}

func newTokenKind(secrets []string, ttl time.Duration) tokenKind {
	kind := tokenKind{ttl: ttl, secrets: make(map[string][]byte, len(secrets))}
	for i, secret := range secrets {
		sum := sha256.Sum256([]byte(secret))
		kid := base64.RawURLEncoding.EncodeToString(sum[:6])
		if i == 0 {
			kind.kid = kid
		}
		kind.secrets[kid] = []byte(secret)
	}
	return kind
}

type Issuer struct {
	issuer        string
	audience      string
	access        tokenKind
	refresh       tokenKind
	verification  tokenKind
	passwordReset tokenKind
	mfa           tokenKind
	now           func() time.Time
}

func New(cfg Config) *Issuer {
	return &Issuer{
		issuer:        cfg.Issuer,
		audience:      cfg.Audience,
		access:        newTokenKind(cfg.AccessSecrets, cfg.AccessTTL),
		refresh:       newTokenKind(cfg.RefreshSecrets, cfg.RefreshTTL),
		verification:  newTokenKind(cfg.VerificationSecrets, cfg.VerificationTTL),
		passwordReset: newTokenKind(cfg.PasswordResetSecrets, cfg.PasswordResetTTL),
		mfa:           newTokenKind(cfg.MfaSecrets, cfg.MfaTTL),
		now:           time.Now,
	}
}

func (i *Issuer) Issue(userId uint64, version uint64) (string, string, error) {
	access, _, err := i.sign(userClaims(accessTokenType, userId, version), i.access)
	if err != nil {
		return "", "", err
	}
	refresh, _, err := i.sign(userClaims(refreshTokenType, userId, version), i.refresh)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (i *Issuer) IssueVerificationToken(email string) (string, time.Time, error) {
	return i.sign(claims{TokenType: verificationTokenType, Email: email}, i.verification)
}

func (i *Issuer) VerificationTokenLifetime() time.Duration {
	return i.verification.ttl
}

func (i *Issuer) IssuePasswordResetToken(userId uint64, version uint64) (string, error) {
	token, _, err := i.sign(userClaims(passwordResetTokenType, userId, version), i.passwordReset)
	return token, err
}

func (i *Issuer) ParseAccessToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, accessTokenType, i.access)
}

func (i *Issuer) ParseRefreshToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, refreshTokenType, i.refresh)
}

func (i *Issuer) ParseVerificationToken(token string) (string, error) {
	c, err := i.parse(token, verificationTokenType, i.verification)
	if err != nil {
		return "", err
	}
	return c.Email, nil
}

func (i *Issuer) ParsePasswordResetToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, passwordResetTokenType, i.passwordReset)
}

func (i *Issuer) IssueMfaToken(userId uint64, version uint64) (string, error) {
	token, _, err := i.sign(userClaims(mfaTokenType, userId, version), i.mfa)
	return token, err
}

func (i *Issuer) ParseMfaToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, mfaTokenType, i.mfa)
}

func userClaims(tokenType string, userId uint64, version uint64) claims {
	return claims{TokenType: tokenType, Version: version, Subject: strconv.FormatUint(userId, 10)}
}

func (i *Issuer) sign(c claims, kind tokenKind) (string, time.Time, error) {
	now := i.now()
	c.ID = rand.Text()
	c.Issuer = i.issuer
	c.Audience = jwt.ClaimStrings{i.audience}
	c.IssuedAt = jwt.NewNumericDate(now)
	c.ExpiresAt = jwt.NewNumericDate(now.Add(kind.ttl))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	token.Header["kid"] = kind.kid
	signed, err := token.SignedString(kind.secrets[kind.kid])
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, c.ExpiresAt.Time, nil
}

func (i *Issuer) parseUser(token string, tokenType string, kind tokenKind) (uint64, uint64, error) {
	c, err := i.parse(token, tokenType, kind)
	if err != nil {
		return 0, 0, err
	}
	userId, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("%w: subject is not a user id", domain.ErrInvalidToken)
	}
	return userId, c.Version, nil
}

func (i *Issuer) parse(token string, tokenType string, kind tokenKind) (claims, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c,
		func(t *jwt.Token) (any, error) {
			kid, _ := t.Header["kid"].(string)
			secret, ok := kind.secrets[kid]
			if !ok {
				return nil, errUnknownSigningKey
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(i.issuer),
		jwt.WithAudience(i.audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(i.now),
	)
	if err != nil {
		return claims{}, fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}
	if c.TokenType != tokenType {
		return claims{}, fmt.Errorf("%w: not a %s token", domain.ErrInvalidToken, tokenType)
	}
	return c, nil
}

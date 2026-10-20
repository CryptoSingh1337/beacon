package tokenissuer

import (
	"crypto/rand"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

const (
	accessTokenType        = "access"
	refreshTokenType       = "refresh"
	verificationTokenType  = "email_verification"
	passwordResetTokenType = "password_reset"
)

type Config struct {
	Issuer              string
	Audience            string
	AccessSecret        []byte
	AccessTTL           time.Duration
	RefreshSecret       []byte
	RefreshTTL          time.Duration
	VerificationSecret  []byte
	VerificationTTL     time.Duration
	PasswordResetSecret []byte
	PasswordResetTTL    time.Duration
}

type claims struct {
	TokenType string `json:"token_type"`
	Email     string `json:"email,omitempty"`
	Version   uint64 `json:"version,omitempty"`
	jwt.RegisteredClaims
}

type Issuer struct {
	cfg Config
	now func() time.Time
}

func New(cfg Config) *Issuer {
	return &Issuer{cfg: cfg, now: time.Now}
}

func (i *Issuer) Issue(userId uint64, version uint64) (string, string, error) {
	access, _, err := i.sign(userClaims(accessTokenType, userId, version), i.cfg.AccessSecret, i.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, _, err := i.sign(userClaims(refreshTokenType, userId, version), i.cfg.RefreshSecret, i.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (i *Issuer) IssueVerificationToken(email string) (string, time.Time, error) {
	return i.sign(claims{TokenType: verificationTokenType, Email: email}, i.cfg.VerificationSecret, i.cfg.VerificationTTL)
}

func (i *Issuer) IssuePasswordResetToken(userId uint64, version uint64) (string, error) {
	token, _, err := i.sign(userClaims(passwordResetTokenType, userId, version), i.cfg.PasswordResetSecret, i.cfg.PasswordResetTTL)
	return token, err
}

func (i *Issuer) ParseAccessToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, accessTokenType, i.cfg.AccessSecret)
}

func (i *Issuer) ParseRefreshToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, refreshTokenType, i.cfg.RefreshSecret)
}

func (i *Issuer) ParseVerificationToken(token string) (string, error) {
	c, err := i.parse(token, verificationTokenType, i.cfg.VerificationSecret)
	if err != nil {
		return "", err
	}
	return c.Email, nil
}

func (i *Issuer) ParsePasswordResetToken(token string) (uint64, uint64, error) {
	return i.parseUser(token, passwordResetTokenType, i.cfg.PasswordResetSecret)
}

func userClaims(tokenType string, userId uint64, version uint64) claims {
	return claims{TokenType: tokenType, Version: version, RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatUint(userId, 10)}}
}

func (i *Issuer) sign(c claims, secret []byte, ttl time.Duration) (string, time.Time, error) {
	now := i.now()
	c.ID = rand.Text()
	c.Issuer = i.cfg.Issuer
	c.Audience = jwt.ClaimStrings{i.cfg.Audience}
	c.IssuedAt = jwt.NewNumericDate(now)
	c.ExpiresAt = jwt.NewNumericDate(now.Add(ttl))
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, c.ExpiresAt.Time, nil
}

func (i *Issuer) parseUser(token string, tokenType string, secret []byte) (uint64, uint64, error) {
	c, err := i.parse(token, tokenType, secret)
	if err != nil {
		return 0, 0, err
	}
	userId, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil {
		return 0, 0, domain.ErrInvalidToken
	}
	return userId, c.Version, nil
}

func (i *Issuer) parse(token string, tokenType string, secret []byte) (claims, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(i.cfg.Issuer),
		jwt.WithAudience(i.cfg.Audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(i.now),
	)
	if err != nil || c.TokenType != tokenType {
		return claims{}, domain.ErrInvalidToken
	}
	return c, nil
}

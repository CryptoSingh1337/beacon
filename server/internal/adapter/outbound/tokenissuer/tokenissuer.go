package tokenissuer

import (
	"crypto/rand"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

const (
	accessTokenType  = "access"
	refreshTokenType = "refresh"
)

type Config struct {
	Issuer        string
	Audience      string
	AccessSecret  []byte
	AccessTTL     time.Duration
	RefreshSecret []byte
	RefreshTTL    time.Duration
}

type claims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

type Issuer struct {
	cfg Config
	now func() time.Time
}

func New(cfg Config) *Issuer {
	return &Issuer{cfg: cfg, now: time.Now}
}

func (i *Issuer) Issue(userId uint64) (string, string, error) {
	access, err := i.sign(userId, accessTokenType, i.cfg.AccessSecret, i.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := i.sign(userId, refreshTokenType, i.cfg.RefreshSecret, i.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (i *Issuer) ParseAccessToken(token string) (uint64, error) {
	return i.parse(token, accessTokenType, i.cfg.AccessSecret)
}

func (i *Issuer) ParseRefreshToken(token string) (uint64, error) {
	return i.parse(token, refreshTokenType, i.cfg.RefreshSecret)
}

func (i *Issuer) sign(userId uint64, tokenType string, secret []byte, ttl time.Duration) (string, error) {
	now := i.now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        rand.Text(),
			Subject:   strconv.FormatUint(userId, 10),
			Issuer:    i.cfg.Issuer,
			Audience:  jwt.ClaimStrings{i.cfg.Audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}).SignedString(secret)
}

func (i *Issuer) parse(token string, tokenType string, secret []byte) (uint64, error) {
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
		return 0, domain.ErrInvalidToken
	}
	userId, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil {
		return 0, domain.ErrInvalidToken
	}
	return userId, nil
}

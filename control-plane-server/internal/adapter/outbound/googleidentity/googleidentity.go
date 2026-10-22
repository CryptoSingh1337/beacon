package googleidentity

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	issuer  = "https://accounts.google.com"
	jwksUrl = "https://www.googleapis.com/oauth2/v3/certs"
)

type claims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type Verifier struct {
	verifier *oidc.IDTokenVerifier
}

func New(ctx context.Context, clientId string) *Verifier {
	return newWithKeySet(oidc.NewRemoteKeySet(ctx, jwksUrl), clientId)
}

func newWithKeySet(keySet oidc.KeySet, clientId string) *Verifier {
	return &Verifier{verifier: oidc.NewVerifier(issuer, keySet, &oidc.Config{ClientID: clientId})}
}

func (v *Verifier) Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error) {
	token, err := v.verifier.Verify(ctx, idToken)
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}
	var c claims
	if err := token.Claims(&c); err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: %w", domain.ErrInvalidToken, err)
	}
	return domain.ExternalIdentity{
		Provider:      domain.GOOGLE,
		Subject:       token.Subject,
		Email:         c.Email,
		EmailVerified: c.EmailVerified,
		Name:          c.Name,
		Picture:       c.Picture,
	}, nil
}

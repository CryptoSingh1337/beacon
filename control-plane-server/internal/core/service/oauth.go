package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	oauthCodeLifetime         = 5 * time.Minute
	oauthAccessTokenLifetime  = time.Hour
	oauthRefreshTokenLifetime = 30 * 24 * time.Hour
	oauthRefreshReuseGrace    = time.Minute
	maxRedirectUris           = 10
	maxRedirectUriLength      = 2048
)

var (
	codeChallengePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	codeVerifierPattern  = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
	errUnknownOAuthToken = fmt.Errorf("%w: unknown OAuth token", domain.ErrInvalidToken)
	errInvalidRefresh    = domain.OAuthError{Code: domain.OAuthInvalidGrant, Description: "refresh_token is unknown, expired or revoked"}
	errReusedRefresh     = domain.OAuthError{Code: domain.OAuthInvalidGrant, Description: "refresh_token was already used, so its grant is revoked"}
)

type OAuthDomainService struct {
	clients port.OAuthClientRepository
	codes   port.OAuthCodeRepository
	grants  port.OAuthGrantRepository
	now     func() time.Time
}

func NewOAuthDomainService(clients port.OAuthClientRepository, codes port.OAuthCodeRepository, grants port.OAuthGrantRepository) *OAuthDomainService {
	return &OAuthDomainService{clients: clients, codes: codes, grants: grants, now: time.Now}
}

func (s *OAuthDomainService) RegisterClient(ctx context.Context, command domain.RegisterOAuthClientCommand) (domain.OAuthClient, string, error) {
	if err := checkRedirectUris(command.RedirectUris); err != nil {
		return domain.OAuthClient{}, "", err
	}
	if err := checkGrantTypes(command.GrantTypes, command.ResponseTypes); err != nil {
		return domain.OAuthClient{}, "", err
	}
	method := command.TokenEndpointAuthMethod
	if method == "" {
		method = domain.OAuthAuthClientSecretBasic
	}
	if !slices.Contains(domain.OAuthAuthMethods, method) {
		return domain.OAuthClient{}, "", domain.OAuthError{Code: domain.OAuthInvalidClientMetadata,
			Description: "token_endpoint_auth_method must be none, client_secret_post or client_secret_basic"}
	}
	name := strings.TrimSpace(command.Name)
	if name == "" {
		redirectUri, _ := url.Parse(command.RedirectUris[0])
		name = redirectUri.Hostname()
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return domain.OAuthClient{}, "", domain.OAuthError{Code: domain.OAuthInvalidClientMetadata,
			Description: fmt.Sprintf("client_name must be at most %d characters", maxNameLength)}
	}
	if hasControlCharacters(name) {
		return domain.OAuthClient{}, "", domain.OAuthError{Code: domain.OAuthInvalidClientMetadata,
			Description: "client_name can't contain control characters"}
	}
	client := domain.OAuthClient{
		Key:                     newKey(),
		Name:                    name,
		RedirectUris:            command.RedirectUris,
		TokenEndpointAuthMethod: method,
		CreatedAt:               s.now(),
	}
	secret := ""
	if method != domain.OAuthAuthNone {
		secret = strings.ToLower(rand.Text())
		secretHash := hashToken(secret)
		client.SecretHash = &secretHash
	}
	client, err := s.clients.Create(ctx, client)
	if err != nil {
		return domain.OAuthClient{}, "", err
	}
	return client, secret, nil
}

func (s *OAuthDomainService) CheckAuthorization(ctx context.Context, query domain.CheckOAuthAuthorizationQuery) (domain.OAuthClient, error) {
	if query.ClientId == "" {
		return domain.OAuthClient{}, fmt.Errorf("%w: client_id is required", domain.ErrInvalidInput)
	}
	client, err := s.clients.FindByKey(ctx, query.ClientId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OAuthClient{}, fmt.Errorf("%w: unknown client_id", domain.ErrInvalidInput)
	}
	if err != nil {
		return domain.OAuthClient{}, err
	}
	if query.RedirectUri == "" {
		return domain.OAuthClient{}, fmt.Errorf("%w: redirect_uri is required", domain.ErrInvalidInput)
	}
	if !matchesRedirectUri(client.RedirectUris, query.RedirectUri) {
		return domain.OAuthClient{}, fmt.Errorf("%w: redirect_uri isn't registered for this client", domain.ErrInvalidInput)
	}
	if query.ResponseType != domain.OAuthResponseTypeCode {
		return domain.OAuthClient{}, fmt.Errorf("%w: response_type must be code", domain.ErrInvalidInput)
	}
	if !codeChallengePattern.MatchString(query.CodeChallenge) {
		return domain.OAuthClient{}, fmt.Errorf("%w: code_challenge must be 43 base64url characters", domain.ErrInvalidInput)
	}
	if query.CodeChallengeMethod != domain.OAuthCodeChallengeS256 {
		return domain.OAuthClient{}, fmt.Errorf("%w: code_challenge_method must be S256", domain.ErrInvalidInput)
	}
	return client, nil
}

func (s *OAuthDomainService) Authorize(ctx context.Context, command domain.AuthorizeOAuthClientCommand) (domain.OAuthCode, string, error) {
	client, err := s.CheckAuthorization(ctx, command.CheckOAuthAuthorizationQuery)
	if err != nil {
		return domain.OAuthCode{}, "", err
	}
	plainCode := strings.ToLower(rand.Text())
	now := s.now()
	code, err := s.codes.Create(ctx, domain.OAuthCode{
		CodeHash:      hashToken(plainCode),
		OAuthClientId: client.Id,
		UserId:        command.UserId,
		RedirectUri:   command.RedirectUri,
		CodeChallenge: command.CodeChallenge,
		ExpiresAt:     now.Add(oauthCodeLifetime),
		CreatedAt:     now,
	})
	if err != nil {
		return domain.OAuthCode{}, "", err
	}
	return code, plainCode, nil
}

func (s *OAuthDomainService) ExchangeCode(ctx context.Context, command domain.ExchangeOAuthCodeCommand) (domain.OAuthGrant, domain.OAuthTokens, error) {
	client, err := s.authenticateClient(ctx, command.ClientId, command.ClientSecret)
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	if command.Code == "" {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidRequest, Description: "code is required"}
	}
	now := s.now()
	code, err := s.codes.Use(ctx, hashToken(command.Code), now)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidGrant,
			Description: "code is unknown, expired or already used"}
	}
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	if code.OAuthClientId != client.Id {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidGrant,
			Description: "code was issued to another client"}
	}
	if command.RedirectUri != code.RedirectUri {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidGrant,
			Description: "redirect_uri doesn't match the authorization request"}
	}
	if !codeVerifierPattern.MatchString(command.CodeVerifier) || pkceChallenge(command.CodeVerifier) != code.CodeChallenge {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidGrant,
			Description: "code_verifier doesn't match the code_challenge"}
	}
	grant, tokens := newOAuthTokens(domain.OAuthGrant{
		UserId:        code.UserId,
		OAuthClientId: client.Id,
		RedirectUri:   code.RedirectUri,
		CreatedAt:     now,
	}, now)
	grant, err = s.grants.Create(ctx, grant)
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	return grant, tokens, nil
}

func (s *OAuthDomainService) Refresh(ctx context.Context, command domain.RefreshOAuthTokensCommand) (domain.OAuthGrant, domain.OAuthTokens, error) {
	client, err := s.authenticateClient(ctx, command.ClientId, command.ClientSecret)
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	if command.RefreshToken == "" {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, domain.OAuthError{Code: domain.OAuthInvalidRequest, Description: "refresh_token is required"}
	}
	refreshTokenHash := hashToken(command.RefreshToken)
	grant, err := s.grants.FindByRefreshTokenHash(ctx, refreshTokenHash)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, s.revokeReusedGrant(ctx, refreshTokenHash, client.Id)
	}
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	now := s.now()
	if grant.IsDeleted || !grant.RefreshTokenExpiresAt.After(now) || grant.OAuthClientId != client.Id {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, errInvalidRefresh
	}
	grant, tokens := newOAuthTokens(grant, now)
	grant, err = s.grants.Rotate(ctx, grant, refreshTokenHash, now)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, errInvalidRefresh
	}
	if err != nil {
		return domain.OAuthGrant{}, domain.OAuthTokens{}, err
	}
	return grant, tokens, nil
}

func (s *OAuthDomainService) revokeReusedGrant(ctx context.Context, refreshTokenHash string, clientId uint64) error {
	grant, err := s.grants.RevokeByUsedRefreshToken(ctx, refreshTokenHash, clientId, s.now().Add(-oauthRefreshReuseGrace))
	if errors.Is(err, domain.ErrNotFound) {
		return errInvalidRefresh
	}
	if err != nil {
		return err
	}
	slog.WarnContext(ctx, "Revoked an OAuth grant whose used refresh token came back", "oauth_grant_id", grant.Id, "user_id", grant.UserId)
	return errReusedRefresh
}

func (s *OAuthDomainService) Authenticate(ctx context.Context, token string) (domain.OAuthGrant, error) {
	grant, err := s.grants.FindByAccessTokenHash(ctx, hashToken(token))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OAuthGrant{}, errUnknownOAuthToken
	}
	if err != nil {
		return domain.OAuthGrant{}, err
	}
	now := s.now()
	if grant.IsDeleted {
		return domain.OAuthGrant{}, fmt.Errorf("%w: OAuth grant was revoked", domain.ErrInvalidToken)
	}
	if !grant.AccessTokenExpiresAt.After(now) {
		return domain.OAuthGrant{}, fmt.Errorf("%w: OAuth token is expired", domain.ErrInvalidToken)
	}
	if !usedRecently(grant.LastUsedAt, now) {
		if err := s.grants.MarkUsed(ctx, grant.Id, now, now.Add(-apiKeyUseInterval)); err != nil {
			slog.WarnContext(ctx, "Failed to record OAuth grant use", "oauth_grant_id", grant.Id, "error", err)
		}
	}
	return grant, nil
}

func (s *OAuthDomainService) List(ctx context.Context, query domain.ListOAuthGrantsQuery) (domain.Page[domain.OAuthGrant], error) {
	return s.grants.FindByUser(ctx, query.UserId, s.now(), query.Page)
}

func (s *OAuthDomainService) Revoke(ctx context.Context, command domain.RevokeOAuthGrantCommand) error {
	_, err := s.grants.Delete(ctx, command.UserId, command.GrantId)
	return err
}

func (s *OAuthDomainService) RevokeAll(ctx context.Context, userId uint64) error {
	return s.grants.DeleteByUser(ctx, userId)
}

func (s *OAuthDomainService) authenticateClient(ctx context.Context, clientId string, secret string) (domain.OAuthClient, error) {
	if clientId == "" {
		return domain.OAuthClient{}, domain.OAuthError{Code: domain.OAuthInvalidRequest, Description: "client_id is required"}
	}
	client, err := s.clients.FindByKey(ctx, clientId)
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrInvalidInput) {
		return domain.OAuthClient{}, domain.OAuthError{Code: domain.OAuthInvalidClient, Description: "unknown client"}
	}
	if err != nil {
		return domain.OAuthClient{}, err
	}
	if client.SecretHash != nil && subtle.ConstantTimeCompare([]byte(hashToken(secret)), []byte(*client.SecretHash)) != 1 {
		return domain.OAuthClient{}, domain.OAuthError{Code: domain.OAuthInvalidClient, Description: "client_secret is missing or wrong"}
	}
	return client, nil
}

func newOAuthTokens(grant domain.OAuthGrant, now time.Time) (domain.OAuthGrant, domain.OAuthTokens) {
	tokens := domain.OAuthTokens{
		AccessToken:  domain.OAuthAccessTokenPrefix + strings.ToLower(rand.Text()),
		RefreshToken: strings.ToLower(rand.Text()),
		ExpiresIn:    oauthAccessTokenLifetime,
	}
	grant.AccessTokenHash = hashToken(tokens.AccessToken)
	grant.AccessTokenExpiresAt = now.Add(oauthAccessTokenLifetime)
	grant.RefreshTokenHash = hashToken(tokens.RefreshToken)
	grant.RefreshTokenExpiresAt = now.Add(oauthRefreshTokenLifetime)
	return grant, tokens
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func checkRedirectUris(uris []string) error {
	if len(uris) == 0 || len(uris) > maxRedirectUris {
		return domain.OAuthError{Code: domain.OAuthInvalidRedirectUri,
			Description: fmt.Sprintf("redirect_uris must hold 1 to %d URIs", maxRedirectUris)}
	}
	for _, uri := range uris {
		if len(uri) > maxRedirectUriLength {
			return domain.OAuthError{Code: domain.OAuthInvalidRedirectUri,
				Description: fmt.Sprintf("a redirect URI must be at most %d characters", maxRedirectUriLength)}
		}
		u, err := url.Parse(uri)
		secure := err == nil && u.Scheme == "https" && u.Host != ""
		loopback := err == nil && u.Scheme == "http" && isLoopback(u.Hostname())
		if !(secure || loopback) || u.User != nil || strings.Contains(uri, "#") {
			return domain.OAuthError{Code: domain.OAuthInvalidRedirectUri,
				Description: fmt.Sprintf("%q must be an https URI, or http on localhost, with no fragment", uri)}
		}
	}
	return nil
}

func checkGrantTypes(grantTypes []string, responseTypes []string) error {
	for _, grantType := range grantTypes {
		if grantType != domain.OAuthGrantAuthorizationCode && grantType != domain.OAuthGrantRefreshToken {
			return domain.OAuthError{Code: domain.OAuthInvalidClientMetadata,
				Description: "grant_types may hold only authorization_code and refresh_token"}
		}
	}
	if len(grantTypes) > 0 && !slices.Contains(grantTypes, domain.OAuthGrantAuthorizationCode) {
		return domain.OAuthError{Code: domain.OAuthInvalidClientMetadata, Description: "grant_types must include authorization_code"}
	}
	for _, responseType := range responseTypes {
		if responseType != domain.OAuthResponseTypeCode {
			return domain.OAuthError{Code: domain.OAuthInvalidClientMetadata, Description: "response_types may hold only code"}
		}
	}
	return nil
}

func matchesRedirectUri(registered []string, uri string) bool {
	for _, candidate := range registered {
		if candidate == uri || sameIgnoringLoopbackPort(candidate, uri) {
			return true
		}
	}
	return false
}

func sameIgnoringLoopbackPort(registered string, requested string) bool {
	r, err := url.Parse(registered)
	if err != nil || r.Scheme != "http" || !isLoopback(r.Hostname()) {
		return false
	}
	q, err := url.Parse(requested)
	if err != nil {
		return false
	}
	r.Host, q.Host = r.Hostname(), q.Hostname()
	return r.String() == q.String()
}

func isLoopback(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

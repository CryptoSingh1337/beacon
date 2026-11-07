package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type OAuthApplicationService struct {
	oauth *service.OAuthDomainService
}

func NewOAuthApplicationService(oauth *service.OAuthDomainService) *OAuthApplicationService {
	return &OAuthApplicationService{oauth: oauth}
}

func (s *OAuthApplicationService) RegisterOAuthClient(ctx context.Context, command domain.RegisterOAuthClientCommand) (domain.OAuthClient, string, error) {
	client, secret, err := s.oauth.RegisterClient(ctx, command)
	if err != nil {
		return domain.OAuthClient{}, "", err
	}
	slog.InfoContext(ctx, "Registered OAuth client", "oauth_client_id", client.Id,
		"token_endpoint_auth_method", client.TokenEndpointAuthMethod)
	return client, secret, nil
}

func (s *OAuthApplicationService) CheckOAuthAuthorization(ctx context.Context, query domain.CheckOAuthAuthorizationQuery) (domain.OAuthClient, error) {
	return s.oauth.CheckAuthorization(ctx, query)
}

func (s *OAuthApplicationService) AuthorizeOAuthClient(ctx context.Context, command domain.AuthorizeOAuthClientCommand) (string, error) {
	code, plainCode, err := s.oauth.Authorize(ctx, command)
	if err != nil {
		return "", err
	}
	slog.InfoContext(ctx, "Authorized OAuth client", "oauth_client_id", code.OAuthClientId)
	return plainCode, nil
}

func (s *OAuthApplicationService) ExchangeOAuthCode(ctx context.Context, command domain.ExchangeOAuthCodeCommand) (domain.OAuthTokens, error) {
	grant, tokens, err := s.oauth.ExchangeCode(ctx, command)
	if err != nil {
		return domain.OAuthTokens{}, err
	}
	slog.InfoContext(ctx, "Connected OAuth client", "oauth_grant_id", grant.Id, "oauth_client_id", grant.OAuthClientId,
		"user_id", grant.UserId)
	return tokens, nil
}

func (s *OAuthApplicationService) RefreshOAuthTokens(ctx context.Context, command domain.RefreshOAuthTokensCommand) (domain.OAuthTokens, error) {
	grant, tokens, err := s.oauth.Refresh(ctx, command)
	if err != nil {
		return domain.OAuthTokens{}, err
	}
	slog.InfoContext(ctx, "Refreshed OAuth tokens", "oauth_grant_id", grant.Id, "user_id", grant.UserId)
	return tokens, nil
}

func (s *OAuthApplicationService) ListOAuthGrants(ctx context.Context, query domain.ListOAuthGrantsQuery) (domain.Page[domain.OAuthGrant], error) {
	return s.oauth.List(ctx, query)
}

func (s *OAuthApplicationService) RevokeOAuthGrant(ctx context.Context, command domain.RevokeOAuthGrantCommand) error {
	if err := s.oauth.Revoke(ctx, command); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Revoked OAuth grant", "oauth_grant_id", command.GrantId)
	return nil
}

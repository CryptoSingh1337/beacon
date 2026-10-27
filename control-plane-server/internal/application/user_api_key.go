package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type UserApiKeyApplicationService struct {
	apiKeys *service.UserApiKeyDomainService
}

func NewUserApiKeyApplicationService(apiKeys *service.UserApiKeyDomainService) *UserApiKeyApplicationService {
	return &UserApiKeyApplicationService{apiKeys: apiKeys}
}

func (s *UserApiKeyApplicationService) CreateUserApiKey(ctx context.Context, command domain.CreateUserApiKeyCommand) (domain.UserApiKey, string, error) {
	apiKey, key, err := s.apiKeys.Create(ctx, command)
	if err != nil {
		return domain.UserApiKey{}, "", err
	}
	slog.InfoContext(ctx, "Created personal API key", "api_key_id", apiKey.Id)
	return apiKey, key, nil
}

func (s *UserApiKeyApplicationService) ListUserApiKeys(ctx context.Context, query domain.ListUserApiKeysQuery) (domain.Page[domain.UserApiKey], error) {
	return s.apiKeys.List(ctx, query)
}

func (s *UserApiKeyApplicationService) RevokeUserApiKey(ctx context.Context, command domain.RevokeUserApiKeyCommand) error {
	if err := s.apiKeys.Revoke(ctx, command); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Revoked personal API key", "api_key_id", command.ApiKeyId)
	return nil
}

package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type ApiKeyApplicationService struct {
	apiKeys    *service.ApiKeyDomainService
	transactor port.Transactor
}

func NewApiKeyApplicationService(apiKeys *service.ApiKeyDomainService, transactor port.Transactor) *ApiKeyApplicationService {
	return &ApiKeyApplicationService{apiKeys: apiKeys, transactor: transactor}
}

func (s *ApiKeyApplicationService) CreateApiKey(ctx context.Context, command domain.CreateApiKeyCommand) (domain.ScopedApiKey, string, error) {
	var apiKey domain.ScopedApiKey
	var key string
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		apiKey, key, err = s.apiKeys.Create(ctx, command)
		return err
	})
	if err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	slog.InfoContext(ctx, "Created API key", "project_id", command.ProjectId, "api_key_id", apiKey.Id, "action_ids", command.ActionIds)
	return apiKey, key, nil
}

func (s *ApiKeyApplicationService) ListApiKeys(ctx context.Context, query domain.ListApiKeysQuery) (domain.Page[domain.ScopedApiKey], error) {
	return s.apiKeys.List(ctx, query)
}

func (s *ApiKeyApplicationService) RevokeApiKey(ctx context.Context, command domain.RevokeApiKeyCommand) error {
	if err := s.apiKeys.Revoke(ctx, command); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Revoked API key", "project_id", command.ProjectId, "api_key_id", command.ApiKeyId)
	return nil
}

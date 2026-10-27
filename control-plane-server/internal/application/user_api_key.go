package application

import (
	"context"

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
	return s.apiKeys.Create(ctx, command)
}

func (s *UserApiKeyApplicationService) ListUserApiKeys(ctx context.Context, query domain.ListUserApiKeysQuery) (domain.Page[domain.UserApiKey], error) {
	return s.apiKeys.List(ctx, query)
}

func (s *UserApiKeyApplicationService) RevokeUserApiKey(ctx context.Context, command domain.RevokeUserApiKeyCommand) error {
	return s.apiKeys.Revoke(ctx, command)
}

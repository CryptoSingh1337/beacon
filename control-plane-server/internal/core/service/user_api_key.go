package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const userApiKeyPrefixLength = 10

type UserApiKeyDomainService struct {
	apiKeys port.UserApiKeyRepository
	now     func() time.Time
}

func NewUserApiKeyDomainService(apiKeys port.UserApiKeyRepository) *UserApiKeyDomainService {
	return &UserApiKeyDomainService{apiKeys: apiKeys, now: time.Now}
}

func (s *UserApiKeyDomainService) Create(ctx context.Context, command domain.CreateUserApiKeyCommand) (domain.UserApiKey, string, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.UserApiKey{}, "", err
	}
	now := s.now()
	if command.ExpiresAt != nil && !command.ExpiresAt.After(now) {
		return domain.UserApiKey{}, "", fmt.Errorf("%w: expires_at must be in the future", domain.ErrInvalidInput)
	}
	key := domain.UserApiKeyPrefix + strings.ToLower(rand.Text())
	apiKey, err := s.apiKeys.Create(ctx, domain.UserApiKey{
		UserId:    command.UserId,
		Name:      name,
		KeyHash:   hashToken(key),
		KeyPrefix: key[:userApiKeyPrefixLength],
		ExpiresAt: command.ExpiresAt,
		CreatedAt: now,
	})
	if err != nil {
		return domain.UserApiKey{}, "", err
	}
	return apiKey, key, nil
}

func (s *UserApiKeyDomainService) List(ctx context.Context, query domain.ListUserApiKeysQuery) (domain.Page[domain.UserApiKey], error) {
	return s.apiKeys.FindByUser(ctx, query.UserId, query.Page)
}

func (s *UserApiKeyDomainService) Revoke(ctx context.Context, command domain.RevokeUserApiKeyCommand) error {
	_, err := s.apiKeys.Delete(ctx, command.UserId, command.ApiKeyId)
	return err
}

func (s *UserApiKeyDomainService) RevokeAll(ctx context.Context, userId uint64) error {
	return s.apiKeys.DeleteByUser(ctx, userId)
}

func (s *UserApiKeyDomainService) Authenticate(ctx context.Context, key string) (domain.UserApiKey, error) {
	apiKey, err := s.apiKeys.FindByHash(ctx, hashToken(key))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.UserApiKey{}, errUnknownApiKey
	}
	if err != nil {
		return domain.UserApiKey{}, err
	}
	now := s.now()
	if err := checkApiKey(apiKey.IsDeleted, apiKey.ExpiresAt, now); err != nil {
		return domain.UserApiKey{}, err
	}
	if !usedRecently(apiKey.LastUsedAt, now) {
		if err := s.apiKeys.MarkUsed(ctx, apiKey.Id, now, now.Add(-apiKeyUseInterval)); err != nil {
			slog.WarnContext(ctx, "Failed to record API key use", "user_api_key_id", apiKey.Id, "error", err)
		}
	}
	return apiKey, nil
}

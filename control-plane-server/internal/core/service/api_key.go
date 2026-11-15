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

const (
	apiKeyPrefixLength = 8
	apiKeyUseInterval  = time.Minute
)

var errUnknownApiKey = fmt.Errorf("%w: unknown API key", domain.ErrInvalidToken)

type ApiKeyDomainService struct {
	apiKeys port.ApiKeyRepository
	actions port.ActionRepository
	now     func() time.Time
}

func NewApiKeyDomainService(apiKeys port.ApiKeyRepository, actions port.ActionRepository) *ApiKeyDomainService {
	return &ApiKeyDomainService{apiKeys: apiKeys, actions: actions, now: time.Now}
}

func (s *ApiKeyDomainService) Create(ctx context.Context, command domain.CreateApiKeyCommand) (domain.ScopedApiKey, string, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	now := s.now()
	if command.ExpiresAt != nil && !command.ExpiresAt.After(now) {
		return domain.ScopedApiKey{}, "", fmt.Errorf("%w: expires_at must be in the future", domain.ErrInvalidInput)
	}
	if err := s.checkScopes(ctx, command.ActionIds); err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	key := domain.ApiKeyPrefix + strings.ToLower(rand.Text())
	apiKey, err := s.apiKeys.Create(ctx, domain.ApiKey{
		Name:      name,
		KeyHash:   hashToken(key),
		KeyPrefix: key[:apiKeyPrefixLength],
		ProjectId: command.ProjectId,
		ExpiresAt: command.ExpiresAt,
		CreatedBy: command.UserId,
		CreatedAt: now,
	})
	if err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	if err := s.apiKeys.AddScopes(ctx, apiKey.Id, command.ActionIds, command.UserId, now); err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	scoped, err := s.apiKeys.FindById(ctx, command.ProjectId, apiKey.Id)
	if err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	return scoped, key, nil
}

func (s *ApiKeyDomainService) List(ctx context.Context, query domain.ListApiKeysQuery) (domain.Page[domain.ScopedApiKey], error) {
	return s.apiKeys.FindByProject(ctx, query.ProjectId, query.Page)
}

func (s *ApiKeyDomainService) Revoke(ctx context.Context, command domain.RevokeApiKeyCommand) (domain.ApiKey, error) {
	return s.apiKeys.Delete(ctx, command.ProjectId, command.ApiKeyId, command.UserId)
}

func (s *ApiKeyDomainService) Authenticate(ctx context.Context, key string) (domain.AuthenticatedApiKey, error) {
	apiKey, err := s.apiKeys.FindByHash(ctx, hashToken(key))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AuthenticatedApiKey{}, errUnknownApiKey
	}
	if err != nil {
		return domain.AuthenticatedApiKey{}, err
	}
	now := s.now()
	if err := checkApiKey(apiKey.IsDeleted, apiKey.ExpiresAt, now); err != nil {
		return domain.AuthenticatedApiKey{}, err
	}
	if !usedRecently(apiKey.LastUsedAt, now) {
		if err := s.apiKeys.MarkUsed(ctx, apiKey.Id, now, now.Add(-apiKeyUseInterval)); err != nil {
			slog.WarnContext(ctx, "Failed to record API key use", "api_key_id", apiKey.Id, "error", err)
		}
	}
	return apiKey, nil
}

func checkApiKey(isDeleted bool, expiresAt *time.Time, now time.Time) error {
	if isDeleted {
		return fmt.Errorf("%w: API key was revoked", domain.ErrInvalidToken)
	}
	if expiresAt != nil && !expiresAt.After(now) {
		return fmt.Errorf("%w: API key is expired", domain.ErrInvalidToken)
	}
	return nil
}

func usedRecently(lastUsedAt *time.Time, now time.Time) bool {
	return lastUsedAt != nil && lastUsedAt.After(now.Add(-apiKeyUseInterval))
}

func (s *ApiKeyDomainService) checkScopes(ctx context.Context, actionIds []uint64) error {
	if len(actionIds) > len(domain.ActionResourceTypes) {
		return fmt.Errorf("%w: action_ids holds at most %d ids, one per action", domain.ErrInvalidInput, len(domain.ActionResourceTypes))
	}
	if err := checkIds(actionIds, "action"); err != nil {
		return err
	}
	actions, err := s.actions.FindAll(ctx)
	if err != nil {
		return err
	}
	found := make([]uint64, 0, len(actions))
	for _, action := range actions {
		found = append(found, action.Id)
	}
	return checkFound(actionIds, found, "action")
}

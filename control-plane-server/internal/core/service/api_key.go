package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	apiKeyPrefix       = "bcn_"
	apiKeyPrefixLength = 8
)

type ApiKeyDomainService struct {
	apiKeys     port.ApiKeyRepository
	access      port.AccessRepository
	permissions port.PermissionRepository
	now         func() time.Time
}

func NewApiKeyDomainService(apiKeys port.ApiKeyRepository, access port.AccessRepository, permissions port.PermissionRepository) *ApiKeyDomainService {
	return &ApiKeyDomainService{apiKeys: apiKeys, access: access, permissions: permissions, now: time.Now}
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
	if err := s.checkScopes(ctx, command); err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	key := apiKeyPrefix + strings.ToLower(rand.Text())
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
	for _, permissionId := range command.PermissionIds {
		_, err := s.apiKeys.AddScope(ctx, domain.ApiKeyScope{
			ApiKeyId:     apiKey.Id,
			PermissionId: permissionId,
			CreatedBy:    command.UserId,
			CreatedAt:    now,
		})
		if err != nil {
			return domain.ScopedApiKey{}, "", err
		}
	}
	scoped, err := s.apiKeys.FindById(ctx, command.ProjectId, apiKey.Id)
	if err != nil {
		return domain.ScopedApiKey{}, "", err
	}
	return scoped, key, nil
}

func (s *ApiKeyDomainService) List(ctx context.Context, query domain.ListApiKeysQuery) ([]domain.ScopedApiKey, error) {
	return s.apiKeys.FindByProject(ctx, query.ProjectId)
}

func (s *ApiKeyDomainService) Revoke(ctx context.Context, command domain.RevokeApiKeyCommand) error {
	_, err := s.apiKeys.Delete(ctx, command.ProjectId, command.ApiKeyId, command.UserId)
	return err
}

func (s *ApiKeyDomainService) checkScopes(ctx context.Context, command domain.CreateApiKeyCommand) error {
	permissions, err := s.permissions.FindAll(ctx)
	if err != nil {
		return err
	}
	names := map[uint64]string{}
	for _, permission := range permissions {
		names[permission.Id] = permission.Name
	}
	seen := map[uint64]bool{}
	for _, permissionId := range command.PermissionIds {
		switch {
		case names[permissionId] == "":
			return fmt.Errorf("%w: unknown permission %d", domain.ErrInvalidInput, permissionId)
		case seen[permissionId]:
			return fmt.Errorf("%w: permission %d is listed more than once", domain.ErrInvalidInput, permissionId)
		}
		seen[permissionId] = true
	}

	grants, err := s.access.FindGrants(ctx, command.UserId, command.ProjectId, 0)
	if err != nil {
		return err
	}
	for _, permissionId := range command.PermissionIds {
		if err := decide(grants, names[permissionId]); err != nil {
			return err
		}
	}
	return nil
}

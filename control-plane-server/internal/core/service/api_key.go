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
	apiKeys      port.ApiKeyRepository
	access       port.AccessRepository
	actions      port.ActionRepository
	environments port.EnvironmentRepository
	now          func() time.Time
}

func NewApiKeyDomainService(apiKeys port.ApiKeyRepository, access port.AccessRepository, actions port.ActionRepository, environments port.EnvironmentRepository) *ApiKeyDomainService {
	return &ApiKeyDomainService{apiKeys: apiKeys, access: access, actions: actions, environments: environments, now: time.Now}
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
	for _, actionId := range command.ActionIds {
		_, err := s.apiKeys.AddScope(ctx, domain.ApiKeyScope{
			ApiKeyId:  apiKey.Id,
			ActionId:  actionId,
			CreatedBy: command.UserId,
			CreatedAt: now,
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
	actions, err := s.actions.FindAll(ctx)
	if err != nil {
		return err
	}
	names := map[uint64]string{}
	for _, action := range actions {
		names[action.Id] = action.Name
	}
	seen := map[uint64]bool{}
	for _, actionId := range command.ActionIds {
		switch {
		case names[actionId] == "":
			return fmt.Errorf("%w: unknown action %d", domain.ErrInvalidInput, actionId)
		case seen[actionId]:
			return fmt.Errorf("%w: action %d is listed more than once", domain.ErrInvalidInput, actionId)
		}
		seen[actionId] = true
	}

	access, err := findProjectAccess(ctx, s.access, command.UserId, command.ProjectId)
	if err != nil {
		return err
	}
	environments, err := s.environments.FindByProject(ctx, command.ProjectId)
	if err != nil {
		return err
	}
	for _, actionId := range command.ActionIds {
		action := names[actionId]
		resources := []string{domain.ProjectResource(command.ProjectKey)}
		if domain.ActionResourceTypes[action] == domain.ENVIRONMENT {
			resources = []string{domain.EnvironmentResource(command.ProjectKey, "*")}
			for _, environment := range environments {
				resources = append(resources, domain.EnvironmentResource(command.ProjectKey, environment.Key))
			}
		}
		for _, resource := range resources {
			if err := decide(access, action, resource); err != nil {
				return err
			}
		}
	}
	return nil
}

package service

import (
	"context"
	"maps"
	"slices"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type AuthorizationDomainService struct {
	access  port.AccessRepository
	actions port.ActionRepository
}

func NewAuthorizationDomainService(access port.AccessRepository, actions port.ActionRepository) *AuthorizationDomainService {
	return &AuthorizationDomainService{access: access, actions: actions}
}

func (s *AuthorizationDomainService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	access, err := findProjectAccess(ctx, s.access, query.UserId, query.ProjectId)
	if err != nil {
		return err
	}
	return decide(access, query.Action, query.Resource)
}

func (s *AuthorizationDomainService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error) {
	accessByProject, err := s.access.FindAccess(ctx, query.UserId, 0)
	if err != nil {
		return nil, err
	}
	accesses := []domain.Access{}
	for _, projectId := range slices.Sorted(maps.Keys(accessByProject)) {
		accesses = append(accesses, accessByProject[projectId])
	}
	return accesses, nil
}

func (s *AuthorizationDomainService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.Access, error) {
	return findProjectAccess(ctx, s.access, query.UserId, query.ProjectId)
}

func (s *AuthorizationDomainService) ListActions(ctx context.Context) ([]domain.Action, error) {
	return s.actions.FindAll(ctx)
}

func findProjectAccess(ctx context.Context, repository port.AccessRepository, userId uint64, projectId uint64) (domain.Access, error) {
	accessByProject, err := repository.FindAccess(ctx, userId, projectId)
	if err != nil {
		return domain.Access{}, err
	}
	access, member := accessByProject[projectId]
	if !member {
		return domain.Access{}, domain.ErrNotFound
	}
	return access, nil
}

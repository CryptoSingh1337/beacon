package service

import (
	"context"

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
	access, err := s.access.FindProjectAccess(ctx, query.UserId, query.ProjectId)
	if err != nil {
		return err
	}
	return decide(access, query.Action, query.Resource)
}

func (s *AuthorizationDomainService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error) {
	accesses, err := s.access.FindAccess(ctx, query.UserId)
	if err != nil {
		return nil, err
	}
	return readable(accesses)
}

func (s *AuthorizationDomainService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.Access, error) {
	return s.access.FindProjectAccess(ctx, query.UserId, query.ProjectId)
}

func (s *AuthorizationDomainService) ListActions(ctx context.Context) ([]domain.Action, error) {
	return s.actions.FindAll(ctx)
}

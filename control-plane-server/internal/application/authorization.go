package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type AuthorizationApplicationService struct {
	authorization *service.AuthorizationDomainService
}

func NewAuthorizationApplicationService(authorization *service.AuthorizationDomainService) *AuthorizationApplicationService {
	return &AuthorizationApplicationService{authorization: authorization}
}

func (s *AuthorizationApplicationService) GetTarget(ctx context.Context, query domain.GetTargetQuery) (domain.Target, error) {
	return s.authorization.GetTarget(ctx, query)
}

func (s *AuthorizationApplicationService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	return s.authorization.Authorize(ctx, query)
}

func (s *AuthorizationApplicationService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error) {
	return s.authorization.ListProjectAccess(ctx, query)
}

func (s *AuthorizationApplicationService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.Access, error) {
	return s.authorization.GetProjectAccess(ctx, query)
}

func (s *AuthorizationApplicationService) ListActions(ctx context.Context) ([]domain.Action, error) {
	return s.authorization.ListActions(ctx)
}

func (s *AuthorizationApplicationService) AuthorizeOrganization(ctx context.Context, query domain.AuthorizeOrganizationQuery) error {
	return s.authorization.AuthorizeOrganization(ctx, query)
}

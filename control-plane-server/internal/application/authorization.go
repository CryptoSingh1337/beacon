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

func (s *AuthorizationApplicationService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	return s.authorization.Authorize(ctx, query)
}

func (s *AuthorizationApplicationService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.ProjectAccess, error) {
	return s.authorization.ListProjectAccess(ctx, query)
}

func (s *AuthorizationApplicationService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.ProjectAccess, error) {
	return s.authorization.GetProjectAccess(ctx, query)
}

func (s *AuthorizationApplicationService) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	return s.authorization.ListPermissions(ctx)
}

package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/service"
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

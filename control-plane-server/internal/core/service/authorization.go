package service

import (
	"context"
	"fmt"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type AuthorizationDomainService struct {
	access port.AccessRepository
}

func NewAuthorizationDomainService(access port.AccessRepository) *AuthorizationDomainService {
	return &AuthorizationDomainService{access: access}
}

func (s *AuthorizationDomainService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	grants, err := s.access.FindGrants(ctx, query.UserId, query.ProjectId, query.EnvironmentId)
	if err != nil {
		return err
	}
	return decide(grants, query.Permission)
}

func decide(grants []domain.Grant, permission string) error {
	var member, environmentRole bool
	for _, grant := range grants {
		if !grant.Override {
			member = member || grant.SubjectType == domain.PROJECT
			environmentRole = environmentRole || grant.SubjectType == domain.ENVIRONMENT
		}
	}
	if !member {
		return domain.ErrNotFound
	}

	roleSubject := domain.PROJECT
	if environmentRole {
		roleSubject = domain.ENVIRONMENT
	}
	var denied, allowed bool
	for _, grant := range grants {
		if grant.Permission != permission {
			continue
		}
		denied = denied || grant.Override && grant.Effect == domain.DENY
		allowed = allowed || grant.Override || grant.SubjectType == roleSubject
	}
	if denied || !allowed {
		return fmt.Errorf("%w: %s", domain.ErrForbidden, permission)
	}
	return nil
}

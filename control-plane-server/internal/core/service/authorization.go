package service

import (
	"context"
	"fmt"
	"maps"
	"slices"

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

func (s *AuthorizationDomainService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.ProjectAccess, error) {
	projectGrants, err := s.access.FindProjectGrants(ctx, query.UserId)
	if err != nil {
		return nil, err
	}

	grantsByProject := map[uint64][]domain.Grant{}
	for _, projectGrant := range projectGrants {
		grantsByProject[projectGrant.ProjectId] = append(grantsByProject[projectGrant.ProjectId], projectGrant.Grant)
	}
	accesses := []domain.ProjectAccess{}
	for _, projectId := range slices.Sorted(maps.Keys(grantsByProject)) {
		access, err := projectAccess(projectId, grantsByProject[projectId])
		if err == nil {
			accesses = append(accesses, access)
		}
	}
	return accesses, nil
}

func (s *AuthorizationDomainService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.ProjectAccess, error) {
	grants, err := s.access.FindGrants(ctx, query.UserId, query.ProjectId, 0)
	if err != nil {
		return domain.ProjectAccess{}, err
	}
	return projectAccess(query.ProjectId, grants)
}

func projectAccess(projectId uint64, grants []domain.Grant) (domain.ProjectAccess, error) {
	access := domain.ProjectAccess{ProjectId: projectId, Permissions: []string{}}
	for _, grant := range grants {
		if !grant.Override {
			access.Role = grant.Role
		}
		if grant.Permission != "" && !slices.Contains(access.Permissions, grant.Permission) && decide(grants, grant.Permission) == nil {
			access.Permissions = append(access.Permissions, grant.Permission)
		}
	}
	if access.Role == "" {
		return domain.ProjectAccess{}, domain.ErrNotFound
	}
	slices.Sort(access.Permissions)
	return access, nil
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

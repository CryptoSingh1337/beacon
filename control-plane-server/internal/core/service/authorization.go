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
	access      port.AccessRepository
	permissions port.PermissionRepository
}

func NewAuthorizationDomainService(access port.AccessRepository, permissions port.PermissionRepository) *AuthorizationDomainService {
	return &AuthorizationDomainService{access: access, permissions: permissions}
}

func (s *AuthorizationDomainService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	grants, err := s.access.FindGrants(ctx, query.UserId, query.ProjectId, query.EnvironmentId)
	if err != nil {
		return err
	}
	return decide(grants, query.Permission)
}

func (s *AuthorizationDomainService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.ProjectAccess, error) {
	grantsByProject, err := s.access.FindProjectGrants(ctx, query.UserId)
	if err != nil {
		return nil, err
	}

	var accesses []domain.ProjectAccess
	for _, projectId := range slices.Sorted(maps.Keys(grantsByProject)) {
		if access, member := projectAccess(projectId, grantsByProject[projectId]); member {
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
	access, member := projectAccess(query.ProjectId, grants)
	if !member {
		return domain.ProjectAccess{}, domain.ErrNotFound
	}
	return access, nil
}

func (s *AuthorizationDomainService) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	return s.permissions.FindAll(ctx)
}

func projectAccess(projectId uint64, grants []domain.Grant) (domain.ProjectAccess, bool) {
	access := domain.ProjectAccess{ProjectId: projectId, Permissions: []string{}}
	for _, grant := range grants {
		if !grant.Override {
			access.Role = grant.Role
		}
		if grant.Permission != "" && decide(grants, grant.Permission) == nil {
			access.Permissions = append(access.Permissions, grant.Permission)
		}
	}
	slices.Sort(access.Permissions)
	access.Permissions = slices.Compact(access.Permissions)
	return access, access.Role != ""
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
	var owner, denied, allowed bool
	for _, grant := range grants {
		owner = owner || !grant.Override && grant.SubjectType == roleSubject && grant.Role == domain.OwnerRole
		if grant.Permission != permission {
			continue
		}
		if grant.Override {
			denied = denied || grant.Effect == domain.DENY
			allowed = allowed || grant.Effect == domain.ALLOW
		} else {
			allowed = allowed || grant.SubjectType == roleSubject
		}
	}
	if denied && !owner || !allowed {
		return fmt.Errorf("%w: %s", domain.ErrForbidden, permission)
	}
	return nil
}

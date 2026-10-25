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
	grantsByProject, err := s.access.FindProjectGrants(ctx, query.UserId, 0)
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
	grantsByProject, err := s.access.FindProjectGrants(ctx, query.UserId, query.ProjectId)
	if err != nil {
		return domain.ProjectAccess{}, err
	}
	access, member := projectAccess(query.ProjectId, grantsByProject[query.ProjectId])
	if !member {
		return domain.ProjectAccess{}, domain.ErrNotFound
	}
	return access, nil
}

func (s *AuthorizationDomainService) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	return s.permissions.FindAll(ctx)
}

func projectAccess(projectId uint64, grants []domain.Grant) (domain.ProjectAccess, bool) {
	var projectGrants []domain.Grant
	environmentGrants := map[uint64][]domain.Grant{}
	for _, grant := range grants {
		if grant.SubjectType == domain.PROJECT {
			projectGrants = append(projectGrants, grant)
		} else {
			environmentGrants[grant.SubjectId] = append(environmentGrants[grant.SubjectId], grant)
		}
	}

	access := domain.ProjectAccess{
		ProjectId:   projectId,
		Role:        roleOf(projectGrants),
		Permissions: allowedPermissions(projectGrants),
	}
	for _, environmentId := range slices.Sorted(maps.Keys(environmentGrants)) {
		role := roleOf(environmentGrants[environmentId])
		if role == "" {
			role = access.Role
		}
		permissions := allowedPermissions(slices.Concat(projectGrants, environmentGrants[environmentId]))
		permissions = slices.DeleteFunc(permissions, func(permission string) bool {
			return domain.PermissionSubjectType(permission) != domain.ENVIRONMENT
		})
		access.Environments = append(access.Environments, domain.EnvironmentAccess{EnvironmentId: environmentId, Role: role, Permissions: permissions})
	}
	return access, access.Role != ""
}

func roleOf(grants []domain.Grant) string {
	for _, grant := range grants {
		if !grant.Override {
			return grant.Role
		}
	}
	return ""
}

func allowedPermissions(grants []domain.Grant) []string {
	permissions := []string{}
	for _, grant := range grants {
		if grant.Permission != "" && decide(grants, grant.Permission) == nil {
			permissions = append(permissions, grant.Permission)
		}
	}
	slices.Sort(permissions)
	return slices.Compact(permissions)
}

func decide(grants []domain.Grant, permission string) error {
	if domain.PermissionSubjectType(permission) == domain.PROJECT {
		grants = slices.DeleteFunc(slices.Clone(grants), func(grant domain.Grant) bool {
			return grant.SubjectType == domain.ENVIRONMENT
		})
	}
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

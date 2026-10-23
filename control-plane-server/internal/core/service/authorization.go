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
	projects port.ProjectRepository
	access   port.AccessRepository
}

func NewAuthorizationDomainService(projects port.ProjectRepository, access port.AccessRepository) *AuthorizationDomainService {
	return &AuthorizationDomainService{projects: projects, access: access}
}

func (s *AuthorizationDomainService) Authorize(ctx context.Context, query domain.AuthorizeQuery) (domain.Project, error) {
	project, err := s.projects.FindByKey(ctx, query.ProjectKey)
	if err != nil {
		return domain.Project{}, err
	}
	grants, err := s.access.FindGrants(ctx, query.UserId, project.Id, query.EnvironmentId)
	if err != nil {
		return domain.Project{}, err
	}
	if err := decide(grants, query.Permission); err != nil {
		return domain.Project{}, err
	}
	return project, nil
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

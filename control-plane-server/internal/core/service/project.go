package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxNameLength = 255
	maxKeyLength  = 64
)

var keyPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

type ProjectDomainService struct {
	projects     port.ProjectRepository
	environments port.EnvironmentRepository
	flags        port.FlagRepository
	roles        port.RoleRepository
	policies     port.PolicyRepository
	access       port.AccessRepository
	invitations  port.InvitationRepository
	apiKeys      port.ApiKeyRepository
	now          func() time.Time
}

func NewProjectDomainService(projects port.ProjectRepository, environments port.EnvironmentRepository, flags port.FlagRepository, roles port.RoleRepository, policies port.PolicyRepository, access port.AccessRepository, invitations port.InvitationRepository, apiKeys port.ApiKeyRepository) *ProjectDomainService {
	return &ProjectDomainService{projects: projects, environments: environments, flags: flags, roles: roles, policies: policies, access: access, invitations: invitations, apiKeys: apiKeys, now: time.Now}
}

func (s *ProjectDomainService) Create(ctx context.Context, command domain.CreateProjectCommand) (domain.Project, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Project{}, err
	}
	now := s.now()
	project, err := s.projects.Create(ctx, domain.Project{
		Key:            newKey(),
		Name:           name,
		Description:    command.Description,
		OrganizationId: command.OrganizationId,
		CreatedBy:      command.UserId,
		CreatedAt:      now,
	})
	if err != nil {
		return domain.Project{}, err
	}
	owner, err := s.roles.FindByName(ctx, project.Id, domain.OwnerRole)
	if err != nil {
		return domain.Project{}, err
	}
	member, err := s.access.CreateMember(ctx, domain.ProjectMember{
		ProjectId: project.Id,
		UserId:    command.UserId,
		CreatedBy: command.UserId,
		CreatedAt: now,
	})
	if err != nil {
		return domain.Project{}, err
	}
	if err := s.access.SetMemberRoles(ctx, member.Id, []uint64{owner.Id}, command.UserId, now); err != nil {
		return domain.Project{}, err
	}
	return project, nil
}

func (s *ProjectDomainService) List(ctx context.Context, query domain.ListProjectsQuery) ([]domain.Project, error) {
	projects, err := s.projects.FindByMember(ctx, query.UserId)
	if err != nil {
		return nil, err
	}
	accesses, err := s.access.FindAccess(ctx, query.UserId)
	if err != nil {
		return nil, err
	}
	accesses, err = readable(accesses)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(projects, func(project domain.Project) bool {
		return !slices.ContainsFunc(accesses, func(access domain.Access) bool { return access.ProjectId == project.Id })
	}), nil
}

func (s *ProjectDomainService) ListInOrganization(ctx context.Context, query domain.ListOrganizationProjectsQuery) ([]domain.Project, error) {
	projects, err := s.List(ctx, domain.ListProjectsQuery{UserId: query.UserId})
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(projects, func(project domain.Project) bool {
		return project.OrganizationId != query.OrganizationId
	}), nil
}

func (s *ProjectDomainService) Get(ctx context.Context, query domain.GetProjectQuery) (domain.Project, error) {
	return s.projects.FindByKey(ctx, query.ProjectKey)
}

func (s *ProjectDomainService) Update(ctx context.Context, command domain.UpdateProjectCommand) (domain.Project, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Project{}, err
	}
	return s.projects.Update(ctx, domain.Project{
		Id:          command.ProjectId,
		Name:        name,
		Description: command.Description,
		UpdatedBy:   &command.UserId,
	})
}

func (s *ProjectDomainService) Delete(ctx context.Context, command domain.DeleteProjectCommand) error {
	if _, err := s.projects.Delete(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.access.DeleteProjectMembers(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.roles.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.policies.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.invitations.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.apiKeys.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	if err := s.flags.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return err
	}
	return s.environments.DeleteByProject(ctx, command.ProjectId, command.UserId)
}

func (s *ProjectDomainService) DeleteByOrganization(ctx context.Context, command domain.DeleteOrganizationCommand) error {
	projects, err := s.projects.FindByOrganization(ctx, command.OrganizationId)
	if err != nil {
		return err
	}
	for _, project := range projects {
		if err := s.Delete(ctx, domain.DeleteProjectCommand{UserId: command.UserId, ProjectId: project.Id}); err != nil {
			return err
		}
	}
	return nil
}

func newKey() string {
	id := uuid.NewV4()
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func validateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("%w: name is required", domain.ErrInvalidInput)
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", fmt.Errorf("%w: name must be at most %d characters", domain.ErrInvalidInput, maxNameLength)
	}
	return name, nil
}

package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxNameLength        = 255
	maxKeyLength         = 64
	maxDescriptionLength = 500
)

var keyPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

type ProjectDomainService struct {
	projects       port.ProjectRepository
	environments   port.EnvironmentRepository
	flags          port.FlagRepository
	roles          port.RoleRepository
	policies       port.PolicyRepository
	access         port.AccessRepository
	invitations    port.InvitationRepository
	apiKeys        port.ApiKeyRepository
	attributes     port.ContextAttributeRepository
	strategies     port.RolloutStrategyRepository
	segments       port.SegmentRepository
	changeRequests port.ChangeRequestRepository
	now            func() time.Time
}

func NewProjectDomainService(projects port.ProjectRepository, environments port.EnvironmentRepository, flags port.FlagRepository, roles port.RoleRepository, policies port.PolicyRepository, access port.AccessRepository, invitations port.InvitationRepository, apiKeys port.ApiKeyRepository, attributes port.ContextAttributeRepository, strategies port.RolloutStrategyRepository, segments port.SegmentRepository, changeRequests port.ChangeRequestRepository) *ProjectDomainService {
	return &ProjectDomainService{projects: projects, environments: environments, flags: flags, roles: roles, policies: policies, access: access, invitations: invitations, apiKeys: apiKeys, attributes: attributes, strategies: strategies, segments: segments, changeRequests: changeRequests, now: time.Now}
}

func (s *ProjectDomainService) Create(ctx context.Context, command domain.CreateProjectCommand) (domain.Project, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Project{}, err
	}
	if err := validateDescription(command.Description); err != nil {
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

func (s *ProjectDomainService) List(ctx context.Context, query domain.ListProjectsQuery) (domain.Page[domain.Project], error) {
	accesses, err := s.access.FindAccessPage(ctx, query.UserId, query.Page)
	if err != nil {
		return domain.Page[domain.Project]{}, err
	}
	return s.readableProjects(ctx, accesses)
}

func (s *ProjectDomainService) ListInOrganization(ctx context.Context, query domain.ListOrganizationProjectsQuery) (domain.Page[domain.Project], error) {
	accesses, err := s.access.FindOrganizationAccess(ctx, query.UserId, query.OrganizationId, query.Page)
	if err != nil {
		return domain.Page[domain.Project]{}, err
	}
	return s.readableProjects(ctx, accesses)
}

func (s *ProjectDomainService) Update(ctx context.Context, command domain.UpdateProjectCommand) (domain.Project, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Project{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Project{}, err
	}
	return s.projects.Update(ctx, domain.Project{
		Id:          command.ProjectId,
		Name:        name,
		Description: command.Description,
		UpdatedBy:   &command.UserId,
	})
}

func (s *ProjectDomainService) Delete(ctx context.Context, command domain.DeleteProjectCommand) (domain.Project, error) {
	project, err := s.projects.Delete(ctx, command.ProjectId, command.UserId)
	if err != nil {
		return domain.Project{}, err
	}
	if err := s.access.DeleteProjectMembers(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.roles.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.policies.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.invitations.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.apiKeys.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.attributes.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.strategies.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.segments.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.flags.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.changeRequests.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	if err := s.environments.DeleteByProject(ctx, command.ProjectId, command.UserId); err != nil {
		return domain.Project{}, err
	}
	return project, nil
}

func (s *ProjectDomainService) DeleteByOrganization(ctx context.Context, command domain.DeleteOrganizationCommand) ([]domain.Project, error) {
	projects, err := s.projects.FindByOrganization(ctx, command.OrganizationId)
	if err != nil {
		return nil, err
	}
	for _, project := range projects {
		if _, err := s.Delete(ctx, domain.DeleteProjectCommand{UserId: command.UserId, ProjectId: project.Id}); err != nil {
			return nil, err
		}
	}
	return projects, nil
}

func (s *ProjectDomainService) readableProjects(ctx context.Context, page domain.Page[domain.Access]) (domain.Page[domain.Project], error) {
	accesses, err := readable(page.Items)
	if err != nil {
		return domain.Page[domain.Project]{}, err
	}
	if len(accesses) == 0 {
		return domain.Page[domain.Project]{Items: []domain.Project{}, NextCursor: page.NextCursor}, nil
	}
	ids := make([]uint64, 0, len(accesses))
	for _, access := range accesses {
		ids = append(ids, access.ProjectId)
	}
	projects, err := s.projects.FindByIds(ctx, ids)
	if err != nil {
		return domain.Page[domain.Project]{}, err
	}
	return domain.Page[domain.Project]{Items: projects, NextCursor: page.NextCursor}, nil
}

func newKey() string {
	id := uuid.NewV4()
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func validateKey(key string) error {
	if len(key) > maxKeyLength || !keyPattern.MatchString(key) {
		return fmt.Errorf("%w: key must use only a-z, 0-9, _ and - and be at most %d characters", domain.ErrInvalidInput, maxKeyLength)
	}
	return nil
}

func validateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("%w: name is required", domain.ErrInvalidInput)
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", fmt.Errorf("%w: name must be at most %d characters", domain.ErrInvalidInput, maxNameLength)
	}
	if hasControlCharacters(name) {
		return "", fmt.Errorf("%w: name can't contain control characters", domain.ErrInvalidInput)
	}
	return name, nil
}

func validateDescription(description *string) error {
	if description != nil && utf8.RuneCountInString(*description) > maxDescriptionLength {
		return fmt.Errorf("%w: description must be at most %d characters", domain.ErrInvalidInput, maxDescriptionLength)
	}
	return nil
}

func hasControlCharacters(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsControl(r) || (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
	})
}

package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type ProjectApplicationService struct {
	projects   *service.ProjectDomainService
	members    *service.OrganizationMemberDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewProjectApplicationService(projects *service.ProjectDomainService, members *service.OrganizationMemberDomainService, audit *service.AuditDomainService, transactor port.Transactor) *ProjectApplicationService {
	return &ProjectApplicationService{projects: projects, members: members, audit: audit, transactor: transactor}
}

func (s *ProjectApplicationService) CreateProject(ctx context.Context, command domain.CreateProjectCommand) (domain.Project, error) {
	var project domain.Project
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		if err := s.members.CheckMember(ctx, command.OrganizationId, command.UserId); err != nil {
			return err
		}
		var err error
		project, err = s.projects.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectLifecycleEvent(ctx, domain.AuditProjectCreated, project, command.UserId)
	})
	if err != nil {
		return domain.Project{}, err
	}
	slog.InfoContext(ctx, "Created project", "project_id", project.Id, "project_key", project.Key, "organization_id", project.OrganizationId)
	return project, nil
}

func (s *ProjectApplicationService) ListProjects(ctx context.Context, query domain.ListProjectsQuery) (domain.Page[domain.Project], error) {
	return s.projects.List(ctx, query)
}

func (s *ProjectApplicationService) ListOrganizationProjects(ctx context.Context, query domain.ListOrganizationProjectsQuery) (domain.Page[domain.Project], error) {
	return s.projects.ListInOrganization(ctx, query)
}

func (s *ProjectApplicationService) UpdateProject(ctx context.Context, command domain.UpdateProjectCommand) (domain.Project, error) {
	var project domain.Project
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		project, err = s.projects.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditProjectUpdated, project.Id, project.Name, command.UserId)
	})
	if err != nil {
		return domain.Project{}, err
	}
	slog.InfoContext(ctx, "Updated project", "project_id", project.Id)
	return project, nil
}

func (s *ProjectApplicationService) DeleteProject(ctx context.Context, command domain.DeleteProjectCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		project, err := s.projects.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectLifecycleEvent(ctx, domain.AuditProjectDeleted, project, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted project", "project_id", command.ProjectId)
	return nil
}

package application

import (
	"context"
	"errors"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type OrganizationApplicationService struct {
	organizations *service.OrganizationDomainService
	projects      *service.ProjectDomainService
	audit         *service.AuditDomainService
	transactor    port.Transactor
}

func NewOrganizationApplicationService(organizations *service.OrganizationDomainService, projects *service.ProjectDomainService, audit *service.AuditDomainService, transactor port.Transactor) *OrganizationApplicationService {
	return &OrganizationApplicationService{organizations: organizations, projects: projects, audit: audit, transactor: transactor}
}

func (s *OrganizationApplicationService) CreateOrganization(ctx context.Context, command domain.CreateOrganizationCommand) (domain.Organization, error) {
	var organization domain.Organization
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		var err error
		organization, err = s.organizations.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, organization.Id, domain.AuditOrganizationCreated, organization.Id, organization.Name, command.UserId)
	})
	if err != nil {
		return domain.Organization{}, err
	}
	slog.InfoContext(ctx, "Created organization", "organization_id", organization.Id, "organization_key", organization.Key)
	return organization, nil
}

func (s *OrganizationApplicationService) ListOrganizations(ctx context.Context, query domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error) {
	return s.organizations.List(ctx, query)
}

func (s *OrganizationApplicationService) GetOrganization(ctx context.Context, query domain.GetOrganizationQuery) (domain.Organization, error) {
	return s.organizations.Get(ctx, query)
}

func (s *OrganizationApplicationService) UpdateOrganization(ctx context.Context, command domain.UpdateOrganizationCommand) (domain.Organization, error) {
	var organization domain.Organization
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		var err error
		organization, err = s.organizations.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, command.OrganizationId, domain.AuditOrganizationUpdated, organization.Id, organization.Name, command.UserId)
	})
	if err != nil {
		return domain.Organization{}, err
	}
	slog.InfoContext(ctx, "Updated organization", "organization_id", organization.Id)
	return organization, nil
}

func (s *OrganizationApplicationService) DeleteOrganization(ctx context.Context, command domain.DeleteOrganizationCommand) error {
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		return deleteOrganization(ctx, s.transactor, s.organizations, s.projects, s.audit, command)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted organization", "organization_id", command.OrganizationId)
	return nil
}

func deleteOrganization(ctx context.Context, transactor port.Transactor, organizations *service.OrganizationDomainService, projects *service.ProjectDomainService, audit *service.AuditDomainService, command domain.DeleteOrganizationCommand) error {
	listed, err := projects.ListByOrganization(ctx, command.OrganizationId)
	if err != nil {
		return err
	}
	for _, project := range listed {
		err := transactor.LockProject(ctx, project.Id)
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		deleted, err := projects.Delete(ctx, domain.DeleteProjectCommand{UserId: command.UserId, ProjectId: project.Id})
		if err != nil {
			return err
		}
		if err := audit.RecordProjectLifecycleEvent(ctx, domain.AuditProjectDeleted, deleted, command.UserId); err != nil {
			return err
		}
	}
	organization, err := organizations.Delete(ctx, command)
	if err != nil {
		return err
	}
	return audit.RecordOrganizationEvent(ctx, command.OrganizationId, domain.AuditOrganizationDeleted, organization.Id, organization.Name, command.UserId)
}

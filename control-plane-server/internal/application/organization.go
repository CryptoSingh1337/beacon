package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type OrganizationApplicationService struct {
	organizations *service.OrganizationDomainService
	projects      *service.ProjectDomainService
	transactor    port.Transactor
}

func NewOrganizationApplicationService(organizations *service.OrganizationDomainService, projects *service.ProjectDomainService, transactor port.Transactor) *OrganizationApplicationService {
	return &OrganizationApplicationService{organizations: organizations, projects: projects, transactor: transactor}
}

func (s *OrganizationApplicationService) CreateOrganization(ctx context.Context, command domain.CreateOrganizationCommand) (domain.Organization, error) {
	var organization domain.Organization
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		organization, err = s.organizations.Create(ctx, command)
		return err
	})
	return organization, err
}

func (s *OrganizationApplicationService) ListOrganizations(ctx context.Context, query domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error) {
	return s.organizations.List(ctx, query)
}

func (s *OrganizationApplicationService) GetOrganization(ctx context.Context, query domain.GetOrganizationQuery) (domain.Organization, error) {
	return s.organizations.Get(ctx, query)
}

func (s *OrganizationApplicationService) UpdateOrganization(ctx context.Context, command domain.UpdateOrganizationCommand) (domain.Organization, error) {
	return s.organizations.Update(ctx, command)
}

func (s *OrganizationApplicationService) DeleteOrganization(ctx context.Context, command domain.DeleteOrganizationCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.projects.DeleteByOrganization(ctx, command); err != nil {
			return err
		}
		return s.organizations.Delete(ctx, command)
	})
}

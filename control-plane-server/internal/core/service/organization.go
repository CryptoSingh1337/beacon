package service

import (
	"context"
	"fmt"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationDomainService struct {
	organizations port.OrganizationRepository
	invitations   port.OrganizationInvitationRepository
	now           func() time.Time
}

func NewOrganizationDomainService(organizations port.OrganizationRepository, invitations port.OrganizationInvitationRepository) *OrganizationDomainService {
	return &OrganizationDomainService{organizations: organizations, invitations: invitations, now: time.Now}
}

func (s *OrganizationDomainService) Create(ctx context.Context, command domain.CreateOrganizationCommand) (domain.Organization, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Organization{}, err
	}
	return createOrganization(ctx, s.organizations, name, command.UserId, s.now())
}

func (s *OrganizationDomainService) List(ctx context.Context, query domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error) {
	return s.organizations.FindByUser(ctx, query.UserId, query.Page)
}

func (s *OrganizationDomainService) Get(ctx context.Context, query domain.GetOrganizationQuery) (domain.Organization, error) {
	return s.organizations.FindByKey(ctx, query.OrganizationKey)
}

func (s *OrganizationDomainService) Update(ctx context.Context, command domain.UpdateOrganizationCommand) (domain.Organization, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Organization{}, err
	}
	return s.organizations.Update(ctx, domain.Organization{Id: command.OrganizationId, Name: name, UpdatedBy: &command.UserId})
}

func (s *OrganizationDomainService) Delete(ctx context.Context, command domain.DeleteOrganizationCommand) (domain.Organization, error) {
	organization, err := s.organizations.Delete(ctx, command.OrganizationId, command.UserId)
	if err != nil {
		return domain.Organization{}, err
	}
	if err := s.organizations.DeleteMembers(ctx, command.OrganizationId, command.UserId); err != nil {
		return domain.Organization{}, err
	}
	if err := s.invitations.DeleteByOrganization(ctx, command.OrganizationId, command.UserId); err != nil {
		return domain.Organization{}, err
	}
	return organization, nil
}

func createOrganization(ctx context.Context, organizations port.OrganizationRepository, name string, ownerId uint64, now time.Time) (domain.Organization, error) {
	organization, err := organizations.Create(ctx, domain.Organization{
		Key:       newKey(),
		Name:      name,
		CreatedBy: ownerId,
		CreatedAt: now,
	})
	if err != nil {
		return domain.Organization{}, err
	}
	err = organizations.CreateMember(ctx, domain.OrganizationMember{
		OrganizationId: organization.Id,
		UserId:         ownerId,
		Role:           domain.OWNER,
		CreatedBy:      ownerId,
		CreatedAt:      now,
	})
	if err != nil {
		return domain.Organization{}, err
	}
	return organization, nil
}

func validateOrganizationRole(role domain.OrganizationRole) error {
	if _, ok := domain.OrganizationRoleActions[role]; !ok {
		return fmt.Errorf("%w: role must be %s, %s or %s", domain.ErrInvalidInput, domain.OWNER, domain.ADMIN, domain.MEMBER)
	}
	return nil
}

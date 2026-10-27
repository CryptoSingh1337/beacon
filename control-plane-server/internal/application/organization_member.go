package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type OrganizationMemberApplicationService struct {
	members    *service.OrganizationMemberDomainService
	transactor port.Transactor
}

func NewOrganizationMemberApplicationService(members *service.OrganizationMemberDomainService, transactor port.Transactor) *OrganizationMemberApplicationService {
	return &OrganizationMemberApplicationService{members: members, transactor: transactor}
}

func (s *OrganizationMemberApplicationService) ListOrganizationMembers(ctx context.Context, query domain.ListOrganizationMembersQuery) (domain.Page[domain.OrganizationMemberWithUser], error) {
	return s.members.List(ctx, query)
}

func (s *OrganizationMemberApplicationService) SetOrganizationMemberRole(ctx context.Context, command domain.SetOrganizationMemberRoleCommand) (domain.OrganizationMemberWithUser, error) {
	var member domain.OrganizationMemberWithUser
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		member, err = s.members.SetRole(ctx, command)
		return err
	})
	return member, err
}

func (s *OrganizationMemberApplicationService) RemoveOrganizationMember(ctx context.Context, command domain.RemoveOrganizationMemberCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Remove(ctx, command)
	})
}

func (s *OrganizationMemberApplicationService) LeaveOrganization(ctx context.Context, command domain.LeaveOrganizationCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Leave(ctx, command)
	})
}

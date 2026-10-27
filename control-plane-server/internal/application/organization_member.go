package application

import (
	"context"
	"log/slog"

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
	if err != nil {
		return domain.OrganizationMemberWithUser{}, err
	}
	slog.InfoContext(ctx, "Changed organization member role", "organization_id", command.OrganizationId, "member_id", member.UserId, "role", member.Role)
	return member, nil
}

func (s *OrganizationMemberApplicationService) RemoveOrganizationMember(ctx context.Context, command domain.RemoveOrganizationMemberCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Remove(ctx, command)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Removed organization member", "organization_id", command.OrganizationId, "member_id", command.MemberId)
	return nil
}

func (s *OrganizationMemberApplicationService) LeaveOrganization(ctx context.Context, command domain.LeaveOrganizationCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Leave(ctx, command)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Left organization", "organization_id", command.OrganizationId)
	return nil
}

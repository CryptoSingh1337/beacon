package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type MemberApplicationService struct {
	members    *service.MemberDomainService
	transactor port.Transactor
}

func NewMemberApplicationService(members *service.MemberDomainService, transactor port.Transactor) *MemberApplicationService {
	return &MemberApplicationService{members: members, transactor: transactor}
}

func (s *MemberApplicationService) ListMembers(ctx context.Context, query domain.ListMembersQuery) ([]domain.Member, error) {
	return s.members.List(ctx, query)
}

func (s *MemberApplicationService) UpdateMemberRole(ctx context.Context, command domain.UpdateMemberRoleCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		member, err = s.members.UpdateRole(ctx, command)
		return err
	})
	return member, err
}

func (s *MemberApplicationService) RemoveMember(ctx context.Context, command domain.RemoveMemberCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Remove(ctx, command)
	})
}

func (s *MemberApplicationService) AddMemberPermissions(ctx context.Context, command domain.AddMemberPermissionsCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		member, err = s.members.AddPermissions(ctx, command)
		return err
	})
	return member, err
}

func (s *MemberApplicationService) RemoveMemberPermissions(ctx context.Context, command domain.RemoveMemberPermissionsCommand) (domain.Member, error) {
	return s.members.RemovePermissions(ctx, command)
}

func (s *MemberApplicationService) SetMemberEnvironmentRole(ctx context.Context, command domain.SetMemberEnvironmentRoleCommand) (domain.Member, error) {
	return s.members.SetEnvironmentRole(ctx, command)
}

func (s *MemberApplicationService) RemoveMemberEnvironmentRole(ctx context.Context, command domain.RemoveMemberEnvironmentRoleCommand) (domain.Member, error) {
	return s.members.RemoveEnvironmentRole(ctx, command)
}

func (s *MemberApplicationService) AddMemberEnvironmentPermissions(ctx context.Context, command domain.AddMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		member, err = s.members.AddEnvironmentPermissions(ctx, command)
		return err
	})
	return member, err
}

func (s *MemberApplicationService) RemoveMemberEnvironmentPermissions(ctx context.Context, command domain.RemoveMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	return s.members.RemoveEnvironmentPermissions(ctx, command)
}

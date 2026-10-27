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

func (s *MemberApplicationService) ListMembers(ctx context.Context, query domain.ListMembersQuery) (domain.Page[domain.Member], error) {
	return s.members.List(ctx, query)
}

func (s *MemberApplicationService) SetMemberRoles(ctx context.Context, command domain.SetMemberRolesCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		member, err = s.members.SetRoles(ctx, command)
		return err
	})
	return member, err
}

func (s *MemberApplicationService) SetMemberPolicy(ctx context.Context, command domain.SetMemberPolicyCommand) (domain.Member, error) {
	return s.members.SetPolicy(ctx, command)
}

func (s *MemberApplicationService) RemoveMemberPolicy(ctx context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, error) {
	return s.members.RemovePolicy(ctx, command)
}

func (s *MemberApplicationService) RemoveMember(ctx context.Context, command domain.RemoveMemberCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Remove(ctx, command)
	})
}

func (s *MemberApplicationService) LeaveProject(ctx context.Context, command domain.LeaveProjectCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.members.Leave(ctx, command)
	})
}

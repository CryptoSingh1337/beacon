package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type MemberApplicationService struct {
	members    *service.MemberDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewMemberApplicationService(members *service.MemberDomainService, audit *service.AuditDomainService, transactor port.Transactor) *MemberApplicationService {
	return &MemberApplicationService{members: members, audit: audit, transactor: transactor}
}

func (s *MemberApplicationService) ListMembers(ctx context.Context, query domain.ListMembersQuery) (domain.Page[domain.Member], error) {
	return s.members.List(ctx, query)
}

func (s *MemberApplicationService) SetMemberRoles(ctx context.Context, command domain.SetMemberRolesCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		member, err = s.members.SetRoles(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditMemberRolesChanged, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return domain.Member{}, err
	}
	slog.InfoContext(ctx, "Set member roles", "project_id", command.ProjectId, "member_id", command.MemberId, "role_ids", command.RoleIds)
	return member, nil
}

func (s *MemberApplicationService) SetMemberPolicy(ctx context.Context, command domain.SetMemberPolicyCommand) (domain.Member, error) {
	var member domain.Member
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		member, err = s.members.SetPolicy(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditMemberPolicyChanged, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return domain.Member{}, err
	}
	slog.InfoContext(ctx, "Set member policy", "project_id", command.ProjectId, "member_id", command.MemberId)
	return member, nil
}

func (s *MemberApplicationService) RemoveMemberPolicy(ctx context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, error) {
	var member domain.Member
	var removed bool
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		member, removed, err = s.members.RemovePolicy(ctx, command)
		if err != nil || !removed {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditMemberPolicyChanged, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return domain.Member{}, err
	}
	if removed {
		slog.InfoContext(ctx, "Removed member policy", "project_id", command.ProjectId, "member_id", command.MemberId)
	}
	return member, nil
}

func (s *MemberApplicationService) RemoveMember(ctx context.Context, command domain.RemoveMemberCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		member, err := s.members.Remove(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditMemberRemoved, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Removed member", "project_id", command.ProjectId, "member_id", command.MemberId)
	return nil
}

func (s *MemberApplicationService) LeaveProject(ctx context.Context, command domain.LeaveProjectCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		project, err := s.members.FindProject(ctx, command.ProjectKey)
		if err != nil {
			return err
		}
		if err := s.transactor.LockProject(ctx, project.Id); err != nil {
			return err
		}
		member, err := s.members.Leave(ctx, command.UserId, project.Id)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, project.Id, domain.AuditMemberLeft, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Left project", "project_key", command.ProjectKey)
	return nil
}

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
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewOrganizationMemberApplicationService(members *service.OrganizationMemberDomainService, audit *service.AuditDomainService, transactor port.Transactor) *OrganizationMemberApplicationService {
	return &OrganizationMemberApplicationService{members: members, audit: audit, transactor: transactor}
}

func (s *OrganizationMemberApplicationService) ListOrganizationMembers(ctx context.Context, query domain.ListOrganizationMembersQuery) (domain.Page[domain.OrganizationMemberWithUser], error) {
	return s.members.List(ctx, query)
}

func (s *OrganizationMemberApplicationService) SetOrganizationMemberRole(ctx context.Context, command domain.SetOrganizationMemberRoleCommand) (domain.OrganizationMemberWithUser, error) {
	var member domain.OrganizationMemberWithUser
	var changed bool
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		var err error
		member, changed, err = s.members.SetRole(ctx, command)
		if err != nil || !changed {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, command.OrganizationId, domain.AuditOrganizationMemberRoleChanged, member.UserId, member.Name, command.UserId)
	})
	if err != nil {
		return domain.OrganizationMemberWithUser{}, err
	}
	if changed {
		slog.InfoContext(ctx, "Changed organization member role", "organization_id", command.OrganizationId, "member_id", member.UserId, "role", member.Role)
	}
	return member, nil
}

func (s *OrganizationMemberApplicationService) RemoveOrganizationMember(ctx context.Context, command domain.RemoveOrganizationMemberCommand) error {
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		member, projectIds, err := s.members.Remove(ctx, command)
		if err != nil {
			return err
		}
		return recordDeparture(ctx, s.audit, command.OrganizationId, domain.AuditOrganizationMemberRemoved, domain.AuditMemberRemoved, member, projectIds, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Removed organization member", "organization_id", command.OrganizationId, "member_id", command.MemberId)
	return nil
}

func (s *OrganizationMemberApplicationService) LeaveOrganization(ctx context.Context, command domain.LeaveOrganizationCommand) error {
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		member, projectIds, err := s.members.Leave(ctx, command)
		if err != nil {
			return err
		}
		return recordDeparture(ctx, s.audit, command.OrganizationId, domain.AuditOrganizationMemberLeft, domain.AuditMemberLeft, member, projectIds, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Left organization", "organization_id", command.OrganizationId)
	return nil
}

func recordDeparture(ctx context.Context, audit *service.AuditDomainService, organizationId uint64, organizationEvent domain.AuditEventType, projectEvent domain.AuditEventType, member domain.OrganizationMemberWithUser, projectIds []uint64, userId uint64) error {
	if err := audit.RecordOrganizationEvent(ctx, organizationId, organizationEvent, member.UserId, member.Name, userId); err != nil {
		return err
	}
	for _, projectId := range projectIds {
		if err := audit.RecordProjectEvent(ctx, projectId, projectEvent, member.UserId, member.Name, userId); err != nil {
			return err
		}
	}
	return nil
}

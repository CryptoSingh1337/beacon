package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type InvitationApplicationService struct {
	invitations *service.InvitationDomainService
	audit       *service.AuditDomainService
	transactor  port.Transactor
	mailer      port.Mailer
}

func NewInvitationApplicationService(invitations *service.InvitationDomainService, audit *service.AuditDomainService, transactor port.Transactor, mailer port.Mailer) *InvitationApplicationService {
	return &InvitationApplicationService{invitations: invitations, audit: audit, transactor: transactor, mailer: mailer}
}

func (s *InvitationApplicationService) InviteMember(ctx context.Context, command domain.InviteMemberCommand) (domain.PendingInvitation, bool, error) {
	var invitation domain.PendingInvitation
	var token string
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		if err := s.transactor.LockProject(ctx, command.Access.ProjectId); err != nil {
			return err
		}
		var err error
		invitation, token, err = s.invitations.Invite(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.Access.ProjectId, domain.AuditInvitationCreated, invitation.Id, invitation.Email, command.UserId)
	})
	if err != nil {
		return domain.PendingInvitation{}, false, err
	}
	slog.InfoContext(ctx, "Invited member", "project_id", invitation.ProjectId, "invitation_id", invitation.Id, "role_id", invitation.RoleId)
	if err := s.mailer.SendInvitationEmail(ctx, invitation, token); err != nil {
		slog.ErrorContext(ctx, "Failed to send invitation email", "invitation_id", invitation.Id, "error", err)
		return invitation, false, nil
	}
	slog.InfoContext(ctx, "Sent invitation email", "invitation_id", invitation.Id)
	return invitation, true, nil
}

func (s *InvitationApplicationService) ListInvitations(ctx context.Context, query domain.ListInvitationsQuery) (domain.Page[domain.PendingInvitation], error) {
	return s.invitations.List(ctx, query)
}

func (s *InvitationApplicationService) ListInvitationRoles(ctx context.Context, query domain.ListInvitationRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	return s.invitations.ListRoles(ctx, query)
}

func (s *InvitationApplicationService) RevokeInvitation(ctx context.Context, command domain.RevokeInvitationCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		invitation, err := s.invitations.Revoke(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditInvitationRevoked, invitation.Id, invitation.Email, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Revoked invitation", "project_id", command.ProjectId, "invitation_id", command.InvitationId)
	return nil
}

func (s *InvitationApplicationService) AcceptInvitation(ctx context.Context, command domain.AcceptInvitationCommand) (domain.Project, error) {
	var project domain.Project
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		invitation, found, err := s.invitations.FindAcceptable(ctx, command)
		if err != nil {
			return err
		}
		project = found
		if err := s.transactor.LockOrganization(ctx, project.OrganizationId); err != nil {
			return err
		}
		if err := s.transactor.LockProject(ctx, project.Id); err != nil {
			return err
		}
		added, err := s.invitations.Accept(ctx, invitation, project, command.UserId)
		if err != nil {
			return err
		}
		if err := s.audit.RecordProjectEvent(ctx, project.Id, domain.AuditMemberJoined, command.UserId, command.Name, command.UserId); err != nil {
			return err
		}
		if added {
			return s.audit.RecordOrganizationEvent(ctx, project.OrganizationId, domain.AuditOrganizationMemberJoined, command.UserId, command.Name, command.UserId)
		}
		return nil
	})
	if err != nil {
		return domain.Project{}, err
	}
	slog.InfoContext(ctx, "Accepted invitation", "project_id", project.Id)
	return project, nil
}

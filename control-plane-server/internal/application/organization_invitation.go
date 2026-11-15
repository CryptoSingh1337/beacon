package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type OrganizationInvitationApplicationService struct {
	invitations *service.OrganizationInvitationDomainService
	audit       *service.AuditDomainService
	transactor  port.Transactor
	mailer      port.Mailer
}

func NewOrganizationInvitationApplicationService(invitations *service.OrganizationInvitationDomainService, audit *service.AuditDomainService, transactor port.Transactor, mailer port.Mailer) *OrganizationInvitationApplicationService {
	return &OrganizationInvitationApplicationService{invitations: invitations, audit: audit, transactor: transactor, mailer: mailer}
}

func (s *OrganizationInvitationApplicationService) InviteOrganizationMember(ctx context.Context, command domain.InviteOrganizationMemberCommand) (domain.PendingOrganizationInvitation, bool, error) {
	var invitation domain.PendingOrganizationInvitation
	var token string
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		if err := s.transactor.LockOrganization(ctx, command.OrganizationId); err != nil {
			return err
		}
		var err error
		invitation, token, err = s.invitations.Invite(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, command.OrganizationId, domain.AuditOrganizationInvitationCreated, invitation.Id, invitation.Email, command.UserId)
	})
	if err != nil {
		return domain.PendingOrganizationInvitation{}, false, err
	}
	slog.InfoContext(ctx, "Invited organization member", "organization_id", invitation.OrganizationId, "invitation_id", invitation.Id, "role", invitation.Role)
	if err := s.mailer.SendOrganizationInvitationEmail(ctx, invitation, token); err != nil {
		slog.ErrorContext(ctx, "Failed to send organization invitation email", "invitation_id", invitation.Id, "error", err)
		return invitation, false, nil
	}
	slog.InfoContext(ctx, "Sent organization invitation email", "invitation_id", invitation.Id)
	return invitation, true, nil
}

func (s *OrganizationInvitationApplicationService) ListOrganizationInvitations(ctx context.Context, query domain.ListOrganizationInvitationsQuery) (domain.Page[domain.PendingOrganizationInvitation], error) {
	return s.invitations.List(ctx, query)
}

func (s *OrganizationInvitationApplicationService) RevokeOrganizationInvitation(ctx context.Context, command domain.RevokeOrganizationInvitationCommand) error {
	err := s.transactor.WithinOrganizationTx(ctx, command.OrganizationId, func(ctx context.Context) error {
		invitation, err := s.invitations.Revoke(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, command.OrganizationId, domain.AuditOrganizationInvitationRevoked, invitation.Id, invitation.Email, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Revoked organization invitation", "organization_id", command.OrganizationId, "invitation_id", command.InvitationId)
	return nil
}

func (s *OrganizationInvitationApplicationService) AcceptOrganizationInvitation(ctx context.Context, command domain.AcceptOrganizationInvitationCommand) (domain.Organization, error) {
	var organization domain.Organization
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		invitation, err := s.invitations.FindAcceptable(ctx, command)
		if err != nil {
			return err
		}
		if err := s.transactor.LockOrganization(ctx, invitation.OrganizationId); err != nil {
			return err
		}
		organization, err = s.invitations.Accept(ctx, invitation, command.UserId)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, organization.Id, domain.AuditOrganizationMemberJoined, command.UserId, command.Name, command.UserId)
	})
	if err != nil {
		return domain.Organization{}, err
	}
	slog.InfoContext(ctx, "Accepted organization invitation", "organization_id", organization.Id)
	return organization, nil
}

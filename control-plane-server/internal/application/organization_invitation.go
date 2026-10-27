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
	transactor  port.Transactor
	mailer      port.Mailer
}

func NewOrganizationInvitationApplicationService(invitations *service.OrganizationInvitationDomainService, transactor port.Transactor, mailer port.Mailer) *OrganizationInvitationApplicationService {
	return &OrganizationInvitationApplicationService{invitations: invitations, transactor: transactor, mailer: mailer}
}

func (s *OrganizationInvitationApplicationService) InviteOrganizationMember(ctx context.Context, command domain.InviteOrganizationMemberCommand) (domain.PendingOrganizationInvitation, bool, error) {
	var invitation domain.PendingOrganizationInvitation
	var token string
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		invitation, token, err = s.invitations.Invite(ctx, command)
		return err
	})
	if err != nil {
		return domain.PendingOrganizationInvitation{}, false, err
	}
	if err := s.mailer.SendOrganizationInvitationEmail(ctx, invitation, token); err != nil {
		slog.ErrorContext(ctx, "Failed to send organization invitation email", "invitation_id", invitation.Id, "error", err)
		return invitation, false, nil
	}
	return invitation, true, nil
}

func (s *OrganizationInvitationApplicationService) ListOrganizationInvitations(ctx context.Context, query domain.ListOrganizationInvitationsQuery) (domain.Page[domain.PendingOrganizationInvitation], error) {
	return s.invitations.List(ctx, query)
}

func (s *OrganizationInvitationApplicationService) RevokeOrganizationInvitation(ctx context.Context, command domain.RevokeOrganizationInvitationCommand) error {
	return s.invitations.Revoke(ctx, command)
}

func (s *OrganizationInvitationApplicationService) AcceptOrganizationInvitation(ctx context.Context, command domain.AcceptOrganizationInvitationCommand) (domain.Organization, error) {
	var organization domain.Organization
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		organization, err = s.invitations.Accept(ctx, command)
		return err
	})
	return organization, err
}

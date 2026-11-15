package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationInvitationDomainService struct {
	invitations        port.OrganizationInvitationRepository
	projectInvitations port.InvitationRepository
	organizations      port.OrganizationRepository
	users              port.UserRepository
	now                func() time.Time
}

func NewOrganizationInvitationDomainService(invitations port.OrganizationInvitationRepository, projectInvitations port.InvitationRepository, organizations port.OrganizationRepository, users port.UserRepository) *OrganizationInvitationDomainService {
	return &OrganizationInvitationDomainService{invitations: invitations, projectInvitations: projectInvitations, organizations: organizations, users: users, now: time.Now}
}

func (s *OrganizationInvitationDomainService) Invite(ctx context.Context, command domain.InviteOrganizationMemberCommand) (domain.PendingOrganizationInvitation, string, error) {
	email, err := normalizeEmail(command.Email)
	if err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	if err := validateOrganizationRole(command.Role); err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	if command.Role == domain.OWNER {
		if err := checkOrganizationOwner(ctx, s.organizations, command.OrganizationId, command.UserId, "only owners can invite an owner"); err != nil {
			return domain.PendingOrganizationInvitation{}, "", err
		}
	}
	if err := s.checkNotMember(ctx, command.OrganizationId, email); err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	now := s.now()
	if err := checkInvitationEmails(ctx, s.projectInvitations, s.invitations, command.UserId, email, now); err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	revoked, err := s.invitations.DeletePendingByEmail(ctx, command.OrganizationId, email, command.UserId)
	if err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	if len(revoked) > 0 {
		slog.InfoContext(ctx, "Revoking earlier pending organization invitation", "organization_id", command.OrganizationId, "invitation_ids", revoked)
	}
	token := rand.Text()
	invitation, err := s.invitations.Create(ctx, domain.OrganizationInvitation{
		OrganizationId: command.OrganizationId,
		Email:          email,
		Role:           command.Role,
		TokenHash:      hashToken(token),
		ExpiresAt:      now.Add(invitationLifetime),
		CreatedBy:      command.UserId,
		CreatedAt:      now,
	})
	if err != nil {
		return domain.PendingOrganizationInvitation{}, "", err
	}
	return invitation, token, nil
}

func (s *OrganizationInvitationDomainService) List(ctx context.Context, query domain.ListOrganizationInvitationsQuery) (domain.Page[domain.PendingOrganizationInvitation], error) {
	return s.invitations.FindPendingByOrganization(ctx, query.OrganizationId, query.Page)
}

func (s *OrganizationInvitationDomainService) Revoke(ctx context.Context, command domain.RevokeOrganizationInvitationCommand) (domain.OrganizationInvitation, error) {
	return s.invitations.Delete(ctx, command.OrganizationId, command.InvitationId, command.UserId)
}

func (s *OrganizationInvitationDomainService) FindAcceptable(ctx context.Context, command domain.AcceptOrganizationInvitationCommand) (domain.OrganizationInvitation, error) {
	invitation, err := s.invitations.FindPendingByTokenHash(ctx, hashToken(command.Token))
	if err != nil {
		return domain.OrganizationInvitation{}, err
	}
	if !s.now().Before(invitation.ExpiresAt) {
		return domain.OrganizationInvitation{}, fmt.Errorf("%w: invitation has expired", domain.ErrNotFound)
	}
	if !strings.EqualFold(invitation.Email, command.Email) {
		return domain.OrganizationInvitation{}, fmt.Errorf("%w: invitation was sent to another email address", domain.ErrForbidden)
	}
	return invitation, nil
}

func (s *OrganizationInvitationDomainService) Accept(ctx context.Context, invitation domain.OrganizationInvitation, userId uint64) (domain.Organization, error) {
	now := s.now()
	if _, err := s.invitations.Accept(ctx, invitation.Id, userId, now); err != nil {
		return domain.Organization{}, err
	}
	err := s.organizations.CreateMember(ctx, domain.OrganizationMember{
		OrganizationId: invitation.OrganizationId,
		UserId:         userId,
		Role:           invitation.Role,
		CreatedBy:      invitation.CreatedBy,
		CreatedAt:      now,
	})
	if err != nil {
		return domain.Organization{}, err
	}
	return s.organizations.FindById(ctx, invitation.OrganizationId)
}

func (s *OrganizationInvitationDomainService) checkNotMember(ctx context.Context, organizationId uint64, email string) error {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.organizations.FindMember(ctx, organizationId, user.Id)
	switch {
	case err == nil:
		return domain.ErrAlreadyOrganizationMember
	case errors.Is(err, domain.ErrNotFound):
		return nil
	}
	return err
}

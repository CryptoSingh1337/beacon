package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type AccountApplicationService struct {
	auth          *service.AuthDomainService
	totp          *service.TotpDomainService
	userApiKeys   *service.UserApiKeyDomainService
	oauth         *service.OAuthDomainService
	organizations *service.OrganizationDomainService
	members       *service.OrganizationMemberDomainService
	projects      *service.ProjectDomainService
	audit         *service.AuditDomainService
	transactor    port.Transactor
	mailer        port.Mailer
}

func NewAccountApplicationService(auth *service.AuthDomainService, totp *service.TotpDomainService, userApiKeys *service.UserApiKeyDomainService, oauth *service.OAuthDomainService, organizations *service.OrganizationDomainService, members *service.OrganizationMemberDomainService, projects *service.ProjectDomainService, audit *service.AuditDomainService, transactor port.Transactor, mailer port.Mailer) *AccountApplicationService {
	return &AccountApplicationService{auth: auth, totp: totp, userApiKeys: userApiKeys, oauth: oauth, organizations: organizations, members: members, projects: projects, audit: audit, transactor: transactor, mailer: mailer}
}

func (s *AccountApplicationService) GetAccountDeletion(ctx context.Context, query domain.GetAccountDeletionQuery) ([]domain.OrganizationWithCounts, error) {
	return s.members.ListSoleOwned(ctx, query.UserId)
}

func (s *AccountApplicationService) DeleteAccount(ctx context.Context, command domain.DeleteAccountCommand) error {
	if err := s.confirmCode(ctx, command); err != nil {
		return err
	}
	var user domain.User
	var deleted, left []uint64
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.transactor.LockUser(ctx, command.UserId); err != nil {
			return err
		}
		memberships, err := s.members.ListMemberships(ctx, command.UserId)
		if err != nil {
			return err
		}
		for _, membership := range memberships {
			organizationId := membership.OrganizationId
			err := s.transactor.LockOrganization(ctx, organizationId)
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			soleOwner, err := s.members.SoleOwner(ctx, organizationId, command.UserId)
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if soleOwner {
				deletion := domain.DeleteOrganizationCommand{UserId: command.UserId, OrganizationId: organizationId}
				if err := deleteOrganization(ctx, s.transactor, s.organizations, s.projects, s.audit, deletion); err != nil {
					return err
				}
				deleted = append(deleted, organizationId)
				continue
			}
			member, projectIds, err := s.members.Leave(ctx, domain.LeaveOrganizationCommand{UserId: command.UserId, OrganizationId: organizationId})
			if err != nil {
				return err
			}
			if err := recordDeparture(ctx, s.audit, organizationId, domain.AuditOrganizationMemberLeft, domain.AuditMemberLeft, member, projectIds, command.UserId); err != nil {
				return err
			}
			left = append(left, organizationId)
		}
		if err := s.userApiKeys.RevokeAll(ctx, command.UserId); err != nil {
			return err
		}
		if err := s.oauth.RevokeAll(ctx, command.UserId); err != nil {
			return err
		}
		if err := s.totp.Disable(ctx, command.UserId); err != nil {
			return err
		}
		user, err = s.auth.DeleteUser(ctx, command.UserId)
		return err
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted account", "deleted_organization_ids", deleted, "left_organization_ids", left)
	sendUserEmail(ctx, user, s.mailer.SendAccountDeletedEmail, "account deleted")
	return nil
}

func (s *AccountApplicationService) confirmCode(ctx context.Context, command domain.DeleteAccountCommand) error {
	enabled, err := s.totp.Enabled(ctx, command.UserId)
	if err != nil || !enabled {
		return err
	}
	if command.Code == "" {
		return fmt.Errorf("%w: code is required", domain.ErrInvalidInput)
	}
	recovery, err := s.totp.VerifyCode(ctx, command.UserId, command.Code)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Confirmed account deletion with a code", "method", codeMethod(recovery))
	return nil
}

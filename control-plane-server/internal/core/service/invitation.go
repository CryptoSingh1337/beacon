package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const invitationLifetime = 7 * 24 * time.Hour

type InvitationDomainService struct {
	invitations   port.InvitationRepository
	projects      port.ProjectRepository
	environments  port.EnvironmentRepository
	users         port.UserRepository
	roles         port.RoleRepository
	policies      port.PolicyRepository
	access        port.AccessRepository
	organizations port.OrganizationRepository
	now           func() time.Time
}

func NewInvitationDomainService(invitations port.InvitationRepository, projects port.ProjectRepository, environments port.EnvironmentRepository, users port.UserRepository, roles port.RoleRepository, policies port.PolicyRepository, access port.AccessRepository, organizations port.OrganizationRepository) *InvitationDomainService {
	return &InvitationDomainService{invitations: invitations, projects: projects, environments: environments, users: users, roles: roles, policies: policies, access: access, organizations: organizations, now: time.Now}
}

func (s *InvitationDomainService) Invite(ctx context.Context, command domain.InviteMemberCommand) (domain.PendingInvitation, string, error) {
	email, err := normalizeEmail(command.Email)
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	roles, err := s.roles.FindByIdsForShare(ctx, command.ProjectId, []uint64{command.RoleId})
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if len(roles) == 0 {
		return domain.PendingInvitation{}, "", fmt.Errorf("%w: unknown role %d", domain.ErrInvalidInput, command.RoleId)
	}
	inviter, err := s.access.FindProjectAccess(ctx, command.UserId, command.ProjectId)
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if err := s.checkGrantable(ctx, inviter, roles[0]); err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if err := s.checkNotMember(ctx, command.ProjectId, email); err != nil {
		return domain.PendingInvitation{}, "", err
	}
	revoked, err := s.invitations.DeletePendingByEmail(ctx, command.ProjectId, email, command.UserId)
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if len(revoked) > 0 {
		slog.InfoContext(ctx, "Revoking earlier pending invitation", "project_id", command.ProjectId, "invitation_ids", revoked)
	}
	token := rand.Text()
	now := s.now()
	invitation, err := s.invitations.Create(ctx, domain.Invitation{
		ProjectId: command.ProjectId,
		Email:     email,
		RoleId:    command.RoleId,
		TokenHash: hashToken(token),
		ExpiresAt: now.Add(invitationLifetime),
		CreatedBy: command.UserId,
		CreatedAt: now,
	})
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	return invitation, token, nil
}

func (s *InvitationDomainService) List(ctx context.Context, query domain.ListInvitationsQuery) (domain.Page[domain.PendingInvitation], error) {
	return s.invitations.FindPendingByProject(ctx, query.ProjectId, query.Page)
}

func (s *InvitationDomainService) Revoke(ctx context.Context, command domain.RevokeInvitationCommand) error {
	_, err := s.invitations.Delete(ctx, command.ProjectId, command.InvitationId, command.UserId)
	return err
}

func (s *InvitationDomainService) Accept(ctx context.Context, command domain.AcceptInvitationCommand) (domain.Project, error) {
	invitation, err := s.invitations.FindPendingByTokenHash(ctx, hashToken(command.Token))
	if err != nil {
		return domain.Project{}, err
	}
	now := s.now()
	if !now.Before(invitation.ExpiresAt) {
		return domain.Project{}, fmt.Errorf("%w: invitation has expired", domain.ErrNotFound)
	}
	if !strings.EqualFold(invitation.Email, command.Email) {
		return domain.Project{}, fmt.Errorf("%w: invitation was sent to another email address", domain.ErrForbidden)
	}
	roles, err := s.roles.FindByIdsForShare(ctx, invitation.ProjectId, []uint64{invitation.RoleId})
	if err != nil {
		return domain.Project{}, err
	}
	if len(roles) == 0 {
		return domain.Project{}, fmt.Errorf("%w: the invitation's role no longer exists", domain.ErrNotFound)
	}
	if _, err := s.invitations.Accept(ctx, invitation.Id, command.UserId, now); err != nil {
		return domain.Project{}, err
	}
	member, err := s.access.CreateMember(ctx, domain.ProjectMember{
		ProjectId: invitation.ProjectId,
		UserId:    command.UserId,
		CreatedBy: invitation.CreatedBy,
		CreatedAt: now,
	})
	if err != nil {
		return domain.Project{}, err
	}
	if err := s.access.SetMemberRoles(ctx, member.Id, []uint64{invitation.RoleId}, invitation.CreatedBy, now); err != nil {
		return domain.Project{}, err
	}
	project, err := s.projects.FindById(ctx, invitation.ProjectId)
	if err != nil {
		return domain.Project{}, err
	}
	added, err := s.organizations.CreateMemberIfAbsent(ctx, domain.OrganizationMember{
		OrganizationId: project.OrganizationId,
		UserId:         command.UserId,
		Role:           domain.MEMBER,
		CreatedBy:      invitation.CreatedBy,
		CreatedAt:      now,
	})
	if err != nil {
		return domain.Project{}, err
	}
	if added {
		slog.InfoContext(ctx, "Adding invitee to the project's organization", "organization_id", project.OrganizationId, "role", domain.MEMBER)
	}
	return project, nil
}

func (s *InvitationDomainService) checkGrantable(ctx context.Context, inviter domain.Access, role domain.Role) error {
	if inviter.Owner {
		return nil
	}
	if isOwnerRole(role) {
		return fmt.Errorf("%w: only owners can invite an owner", domain.ErrForbidden)
	}
	withPolicies, err := s.roles.FindById(ctx, inviter.ProjectId, role.Id)
	if err != nil {
		return err
	}
	policyIds := make([]uint64, 0, len(withPolicies.Policies))
	for _, policy := range withPolicies.Policies {
		policyIds = append(policyIds, policy.Id)
	}
	policies, err := s.policies.FindByIdsForShare(ctx, inviter.ProjectId, policyIds)
	if err != nil {
		return err
	}
	granted := domain.Access{ProjectId: inviter.ProjectId, ProjectKey: inviter.ProjectKey}
	for _, policy := range policies {
		granted.Documents = append(granted.Documents, policy.Document)
	}
	environments, err := s.environments.FindByProject(ctx, inviter.ProjectId)
	if err != nil {
		return err
	}
	for _, action := range slices.Sorted(maps.Keys(domain.ActionResourceTypes)) {
		for _, resource := range actionResources(inviter.ProjectKey, action, environments) {
			err := decide(granted, action, resource)
			if errors.Is(err, domain.ErrForbidden) {
				continue
			}
			if err != nil {
				return err
			}
			err = decide(inviter, action, resource)
			if errors.Is(err, domain.ErrForbidden) {
				return fmt.Errorf("%w: the role grants %s on %s", domain.ErrForbidden, action, resource)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *InvitationDomainService) checkNotMember(ctx context.Context, projectId uint64, email string) error {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.access.FindProjectMember(ctx, projectId, user.Id)
	switch {
	case err == nil:
		return domain.ErrAlreadyMember
	case errors.Is(err, domain.ErrNotFound):
		return nil
	}
	return err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

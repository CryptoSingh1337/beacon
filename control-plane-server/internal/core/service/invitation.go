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

const (
	invitationLifetime         = 7 * 24 * time.Hour
	invitationEmailWindow      = 24 * time.Hour
	maxInviterInvitationEmails = 50
	maxAddressInvitationEmails = 5
	maxRoleCheckTests          = 1_000_000
)

type InvitationDomainService struct {
	invitations             port.InvitationRepository
	organizationInvitations port.OrganizationInvitationRepository
	projects                port.ProjectRepository
	environments            port.EnvironmentRepository
	users                   port.UserRepository
	roles                   port.RoleRepository
	policies                port.PolicyRepository
	access                  port.AccessRepository
	organizations           port.OrganizationRepository
	now                     func() time.Time
}

func NewInvitationDomainService(invitations port.InvitationRepository, organizationInvitations port.OrganizationInvitationRepository, projects port.ProjectRepository, environments port.EnvironmentRepository, users port.UserRepository, roles port.RoleRepository, policies port.PolicyRepository, access port.AccessRepository, organizations port.OrganizationRepository) *InvitationDomainService {
	return &InvitationDomainService{invitations: invitations, organizationInvitations: organizationInvitations, projects: projects, environments: environments, users: users, roles: roles, policies: policies, access: access, organizations: organizations, now: time.Now}
}

func (s *InvitationDomainService) Invite(ctx context.Context, command domain.InviteMemberCommand) (domain.PendingInvitation, string, error) {
	email, err := normalizeEmail(command.Email)
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	roles, err := s.roles.FindByIds(ctx, command.Access.ProjectId, []uint64{command.RoleId})
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if len(roles) == 0 {
		return domain.PendingInvitation{}, "", fmt.Errorf("%w: unknown role %d", domain.ErrInvalidInput, command.RoleId)
	}
	if err := s.checkGrantable(ctx, command.Access, roles[0].Id); err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if err := s.checkNotMember(ctx, command.Access.ProjectId, email); err != nil {
		return domain.PendingInvitation{}, "", err
	}
	now := s.now()
	if err := checkInvitationEmails(ctx, s.invitations, s.organizationInvitations, command.UserId, email, now); err != nil {
		return domain.PendingInvitation{}, "", err
	}
	revoked, err := s.invitations.DeletePendingByEmail(ctx, command.Access.ProjectId, email, command.UserId)
	if err != nil {
		return domain.PendingInvitation{}, "", err
	}
	if len(revoked) > 0 {
		slog.InfoContext(ctx, "Revoking earlier pending invitation", "project_id", command.Access.ProjectId, "invitation_ids", revoked)
	}
	token := rand.Text()
	invitation, err := s.invitations.Create(ctx, domain.Invitation{
		ProjectId: command.Access.ProjectId,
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

func (s *InvitationDomainService) ListRoles(ctx context.Context, query domain.ListInvitationRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	inviter := query.Access
	page, err := s.roles.FindByProject(ctx, inviter.ProjectId, query.Page)
	if err != nil {
		return domain.Page[domain.RoleWithPolicies]{}, err
	}
	if inviter.Owner {
		return page, nil
	}
	policies, err := s.policies.FindByIds(ctx, inviter.ProjectId, policyIds(page.Items))
	if err != nil {
		return domain.Page[domain.RoleWithPolicies]{}, err
	}
	environments, err := s.environments.FindByProject(ctx, inviter.ProjectId)
	if err != nil {
		return domain.Page[domain.RoleWithPolicies]{}, err
	}
	documents := documentsById(policies)
	resources := checkedResources(inviter.ProjectKey, environments)
	inviterAllowed, err := allowedResources(ctx, inviter.Documents, resources)
	if err != nil {
		return domain.Page[domain.RoleWithPolicies]{}, err
	}
	kept := make([]domain.RoleWithPolicies, 0, len(page.Items))
	spent := 0
	for i, role := range page.Items {
		tests := roleCheckTests(role, documents, resources)
		if i > 0 && spent+tests > maxRoleCheckTests {
			cursor := page.Items[i-1].Id
			return domain.Page[domain.RoleWithPolicies]{Items: kept, NextCursor: &cursor}, nil
		}
		spent += tests
		err := grantable(ctx, inviterAllowed, role, documents, resources)
		if errors.Is(err, domain.ErrForbidden) {
			continue
		}
		if err != nil {
			return domain.Page[domain.RoleWithPolicies]{}, err
		}
		kept = append(kept, role)
	}
	return domain.Page[domain.RoleWithPolicies]{Items: kept, NextCursor: page.NextCursor}, nil
}

func (s *InvitationDomainService) Revoke(ctx context.Context, command domain.RevokeInvitationCommand) (domain.Invitation, error) {
	return s.invitations.Delete(ctx, command.ProjectId, command.InvitationId, command.UserId)
}

func (s *InvitationDomainService) FindAcceptable(ctx context.Context, command domain.AcceptInvitationCommand) (domain.Invitation, domain.Project, error) {
	invitation, err := s.invitations.FindPendingByTokenHash(ctx, hashToken(command.Token))
	if err != nil {
		return domain.Invitation{}, domain.Project{}, err
	}
	if !s.now().Before(invitation.ExpiresAt) {
		return domain.Invitation{}, domain.Project{}, fmt.Errorf("%w: invitation has expired", domain.ErrNotFound)
	}
	if !strings.EqualFold(invitation.Email, command.Email) {
		return domain.Invitation{}, domain.Project{}, fmt.Errorf("%w: invitation was sent to another email address", domain.ErrForbidden)
	}
	project, err := s.projects.FindById(ctx, invitation.ProjectId)
	if err != nil {
		return domain.Invitation{}, domain.Project{}, err
	}
	return invitation, project, nil
}

func (s *InvitationDomainService) Accept(ctx context.Context, invitation domain.Invitation, project domain.Project, userId uint64) (bool, error) {
	roles, err := s.roles.FindByIds(ctx, invitation.ProjectId, []uint64{invitation.RoleId})
	if err != nil {
		return false, err
	}
	if len(roles) == 0 {
		return false, fmt.Errorf("%w: the invitation's role no longer exists", domain.ErrNotFound)
	}
	now := s.now()
	if _, err := s.invitations.Accept(ctx, invitation.Id, userId, now); err != nil {
		return false, err
	}
	member, err := s.access.CreateMember(ctx, domain.ProjectMember{
		ProjectId: invitation.ProjectId,
		UserId:    userId,
		CreatedBy: invitation.CreatedBy,
		CreatedAt: now,
	})
	if err != nil {
		return false, err
	}
	if err := s.access.SetMemberRoles(ctx, member.Id, []uint64{invitation.RoleId}, invitation.CreatedBy, now); err != nil {
		return false, err
	}
	added, err := s.organizations.CreateMemberIfAbsent(ctx, domain.OrganizationMember{
		OrganizationId: project.OrganizationId,
		UserId:         userId,
		Role:           domain.MEMBER,
		CreatedBy:      invitation.CreatedBy,
		CreatedAt:      now,
	})
	if err != nil {
		return false, err
	}
	if added {
		slog.InfoContext(ctx, "Adding invitee to the project's organization", "organization_id", project.OrganizationId, "role", domain.MEMBER)
	}
	return added, nil
}

func (s *InvitationDomainService) checkGrantable(ctx context.Context, inviter domain.Access, roleId uint64) error {
	if inviter.Owner {
		return nil
	}
	role, err := s.roles.FindById(ctx, inviter.ProjectId, roleId)
	if err != nil {
		return err
	}
	policies, err := s.policies.FindByIds(ctx, inviter.ProjectId, policyIds([]domain.RoleWithPolicies{role}))
	if err != nil {
		return err
	}
	environments, err := s.environments.FindByProject(ctx, inviter.ProjectId)
	if err != nil {
		return err
	}
	resources := checkedResources(inviter.ProjectKey, environments)
	inviterAllowed, err := allowedResources(ctx, inviter.Documents, resources)
	if err != nil {
		return err
	}
	return grantable(ctx, inviterAllowed, role, documentsById(policies), resources)
}

func policyIds(roles []domain.RoleWithPolicies) []uint64 {
	var ids []uint64
	for _, role := range roles {
		for _, policy := range role.Policies {
			ids = append(ids, policy.Id)
		}
	}
	return ids
}

func documentsById(policies []domain.Policy) map[uint64]domain.PolicyDocument {
	documents := make(map[uint64]domain.PolicyDocument, len(policies))
	for _, policy := range policies {
		documents[policy.Id] = policy.Document
	}
	return documents
}

func roleCheckTests(role domain.RoleWithPolicies, documents map[uint64]domain.PolicyDocument, resources map[domain.ResourceType][]string) int {
	checked := len(resources[domain.PROJECT]) + len(resources[domain.ENVIRONMENT])
	tests := 0
	for _, policy := range role.Policies {
		for _, statement := range documents[policy.Id].Statements {
			tests += len(statement.Resources) * checked
		}
	}
	return tests
}

func grantable(ctx context.Context, inviterAllowed map[string][]bool, role domain.RoleWithPolicies, documents map[uint64]domain.PolicyDocument, resources map[domain.ResourceType][]string) error {
	if isOwnerRole(role.ProjectId, role.Name) {
		return fmt.Errorf("%w: only owners can invite an owner", domain.ErrForbidden)
	}
	var roleDocuments []domain.PolicyDocument
	for _, policy := range role.Policies {
		if document, ok := documents[policy.Id]; ok {
			roleDocuments = append(roleDocuments, document)
		}
	}
	granted, err := allowedResources(ctx, roleDocuments, resources)
	if err != nil {
		return err
	}
	for _, action := range slices.Sorted(maps.Keys(domain.ActionResourceTypes)) {
		for i, resource := range resources[domain.ActionResourceTypes[action]] {
			if granted[action][i] && !inviterAllowed[action][i] {
				return fmt.Errorf("%w: the role grants %s on %s", domain.ErrForbidden, action, resource)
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

func checkInvitationEmails(ctx context.Context, projectInvitations port.InvitationRepository, organizationInvitations port.OrganizationInvitationRepository, inviterId uint64, email string, now time.Time) error {
	since := now.Add(-invitationEmailWindow)
	projectSent, err := projectInvitations.CountSentBy(ctx, inviterId, since)
	if err != nil {
		return err
	}
	organizationSent, err := organizationInvitations.CountSentBy(ctx, inviterId, since)
	if err != nil {
		return err
	}
	if projectSent+organizationSent >= maxInviterInvitationEmails {
		slog.WarnContext(ctx, "Invitation refused: the inviter reached the email limit", "user_id", inviterId)
		return fmt.Errorf("%w: you can send %d a day", domain.ErrTooManyInvitations, maxInviterInvitationEmails)
	}
	projectReceived, err := projectInvitations.CountSentTo(ctx, email, since)
	if err != nil {
		return err
	}
	organizationReceived, err := organizationInvitations.CountSentTo(ctx, email, since)
	if err != nil {
		return err
	}
	if projectReceived+organizationReceived >= maxAddressInvitationEmails {
		slog.WarnContext(ctx, "Invitation refused: the address reached the email limit", "user_id", inviterId)
		return fmt.Errorf("%w: %s can receive %d a day", domain.ErrTooManyInvitations, email, maxAddressInvitationEmails)
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

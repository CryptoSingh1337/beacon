package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeInvitations struct {
	invitations     map[uint64]domain.Invitation
	nextId          uint64
	deletedProjects []uint64
}

func pending(invitation domain.Invitation) bool {
	return invitation.AcceptedAt == nil && !invitation.IsDeleted
}

func (f *fakeInvitations) Create(_ context.Context, invitation domain.Invitation) (domain.PendingInvitation, error) {
	f.nextId++
	invitation.Id = f.nextId
	f.invitations[invitation.Id] = invitation
	return domain.PendingInvitation{
		Id:        invitation.Id,
		ProjectId: invitation.ProjectId,
		Email:     invitation.Email,
		ExpiresAt: invitation.ExpiresAt,
		CreatedAt: invitation.CreatedAt,
	}, nil
}

func (f *fakeInvitations) FindPendingByProject(context.Context, uint64, domain.PageRequest) (domain.Page[domain.PendingInvitation], error) {
	return domain.Page[domain.PendingInvitation]{}, nil
}

func (f *fakeInvitations) FindPendingByTokenHash(_ context.Context, tokenHash string) (domain.Invitation, error) {
	for _, invitation := range f.invitations {
		if pending(invitation) && invitation.TokenHash == tokenHash {
			return invitation, nil
		}
	}
	return domain.Invitation{}, domain.ErrNotFound
}

func (f *fakeInvitations) CountSentBy(_ context.Context, userId uint64, since time.Time) (int, error) {
	count := 0
	for _, invitation := range f.invitations {
		if invitation.CreatedBy == userId && invitation.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (f *fakeInvitations) CountSentTo(_ context.Context, email string, since time.Time) (int, error) {
	count := 0
	for _, invitation := range f.invitations {
		if strings.EqualFold(invitation.Email, email) && invitation.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (f *fakeInvitations) Accept(_ context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.Invitation, error) {
	invitation, ok := f.invitations[id]
	if !ok || !pending(invitation) {
		return domain.Invitation{}, domain.ErrNotFound
	}
	invitation.AcceptedAt, invitation.UpdatedBy = &acceptedAt, &acceptedBy
	f.invitations[id] = invitation
	return invitation, nil
}

func (f *fakeInvitations) Delete(_ context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Invitation, error) {
	invitation, ok := f.invitations[id]
	if !ok || !pending(invitation) || invitation.ProjectId != projectId {
		return domain.Invitation{}, domain.ErrNotFound
	}
	invitation.IsDeleted, invitation.UpdatedBy = true, &deletedBy
	f.invitations[id] = invitation
	return invitation, nil
}

func (f *fakeInvitations) DeletePendingByEmail(_ context.Context, projectId uint64, email string, deletedBy uint64) ([]uint64, error) {
	var revoked []uint64
	for id, invitation := range f.invitations {
		if pending(invitation) && invitation.ProjectId == projectId && strings.EqualFold(invitation.Email, email) {
			invitation.IsDeleted, invitation.UpdatedBy = true, &deletedBy
			f.invitations[id] = invitation
			revoked = append(revoked, invitation.Id)
		}
	}
	return revoked, nil
}

func (f *fakeInvitations) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

const flagEditorRoleId uint64 = 23

type invitationFixture struct {
	svc                     *InvitationDomainService
	invitations             *fakeInvitations
	organizationInvitations *fakeOrganizationInvitations
	access                  *fakeAccess
	organizations           *fakeOrganizations
}

func newInvitationFixture() invitationFixture {
	f := invitationFixture{
		invitations:             &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		organizationInvitations: newFakeOrganizationInvitations(),
		access:                  &fakeAccess{accesses: map[uint64]domain.Access{5: {ProjectId: 5, ProjectKey: "k5", Owner: true}}},
		organizations:           newFakeOrganizations(),
	}
	projects := &fakeProjects{projects: map[uint64]domain.Project{5: {Id: 5, Name: "Checkout", OrganizationId: 4}}}
	environments := &fakeEnvironments{environments: map[uint64]domain.Environment{
		1: {Id: 1, ProjectId: 5, Key: "production"},
		2: {Id: 2, ProjectId: 5, Key: "staging"},
	}}
	users := &fakeUsers{users: map[uint64]domain.User{
		3: {Id: 3, Name: "Alice", Email: "alice@example.com"},
		9: {Id: 9, Name: "Bob", Email: "bob@example.com"},
	}}
	roles := builtInRoles()
	roles.roles = append(roles.roles,
		domain.Role{Id: releaseRoleId, ProjectId: new(uint64(5)), Name: "Release manager"},
		domain.Role{Id: 21, ProjectId: new(uint64(6)), Name: "Auditor"},
		domain.Role{Id: 22, ProjectId: new(uint64(5)), Name: "Retired", IsDeleted: true},
		domain.Role{Id: flagEditorRoleId, ProjectId: new(uint64(5)), Name: "Flag editor"},
	)
	roles.policies = map[uint64][]uint64{ownerRoleId: {1}, editorRoleId: {2}, viewerRoleId: {3}, releaseRoleId: {50}, flagEditorRoleId: {51}}
	policies := builtInPolicies()
	policies.policies = append(policies.policies,
		domain.Policy{Id: 50, ProjectId: new(uint64(5)), Name: "Release", Document: document(domain.Statement{
			Effect:    domain.ALLOW,
			Actions:   []string{domain.EnvironmentRead, domain.FlagUpdate},
			Resources: []string{"project/*/environment/production"},
		})},
		domain.Policy{Id: 51, ProjectId: new(uint64(5)), Name: "Flags", Document: document(statement(domain.ALLOW, domain.FlagUpdate, "project/*/environment/*"))},
	)
	f.svc = NewInvitationDomainService(f.invitations, f.organizationInvitations, projects, environments, users, roles, policies, f.access, f.organizations)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f invitationFixture) accept(command domain.AcceptInvitationCommand) (domain.Project, bool, error) {
	invitation, project, err := f.svc.FindAcceptable(context.Background(), command)
	if err != nil {
		return domain.Project{}, false, err
	}
	added, err := f.svc.Accept(context.Background(), invitation, project, command.UserId)
	return project, added, err
}

func (f invitationFixture) addInvitation(invitation domain.Invitation) {
	f.invitations.invitations[invitation.Id] = invitation
	f.invitations.nextId = max(f.invitations.nextId, invitation.Id)
}

func TestInvite(t *testing.T) {
	tests := []struct {
		name   string
		roleId uint64
		owner  bool
	}{
		{"built-in role", editorRoleId, false},
		{"custom role", releaseRoleId, false},
		{"owner by an owner", ownerRoleId, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			access := domain.Access{ProjectId: 5, ProjectKey: "k5", Owner: tt.owner, Documents: []domain.PolicyDocument{editorDocument()}}
			f.access.addMember(6, 9, editorRoleId)
			f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", TokenHash: "old"})

			invitation, token, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, Access: access, Email: " Bob@Example.com ", RoleId: tt.roleId})
			if err != nil {
				t.Fatalf("Invite: %v", err)
			}
			if invitation.Id != 2 {
				t.Fatalf("invitation = %+v, want invitation 2", invitation)
			}
			want := domain.Invitation{Id: 2, ProjectId: 5, Email: "bob@example.com", RoleId: tt.roleId, TokenHash: hashToken(token), ExpiresAt: now.Add(7 * 24 * time.Hour), CreatedBy: 3, CreatedAt: now}
			if token == "" || f.invitations.invitations[2] != want {
				t.Fatalf("stored = %+v with token %q, want %+v", f.invitations.invitations[2], token, want)
			}
			if replaced := f.invitations.invitations[1]; !replaced.IsDeleted || *replaced.UpdatedBy != 3 {
				t.Fatalf("previous invitation = %+v, want it deleted by user 3", replaced)
			}
		})
	}
}

func TestInvite_Invalid(t *testing.T) {
	tests := []struct {
		name   string
		email  string
		roleId uint64
		owner  bool
		member bool
		want   error
	}{
		{"invalid email", "not-an-email", editorRoleId, true, false, domain.ErrInvalidInput},
		{"unknown role", "carol@example.com", 99, true, false, domain.ErrInvalidInput},
		{"another project's role", "carol@example.com", 21, true, false, domain.ErrInvalidInput},
		{"deleted role", "carol@example.com", 22, true, false, domain.ErrInvalidInput},
		{"owner by a non-owner", "carol@example.com", ownerRoleId, false, false, domain.ErrForbidden},
		{"already a member", "BOB@example.com", editorRoleId, true, true, domain.ErrAlreadyMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			access := domain.Access{ProjectId: 5, ProjectKey: "k5", Owner: tt.owner}
			if tt.member {
				f.access.addMember(5, 9, viewerRoleId)
			}
			_, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, Access: access, Email: tt.email, RoleId: tt.roleId})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.invitations.invitations) != 0 {
				t.Fatalf("created %d invitations, want none", len(f.invitations.invitations))
			}
		})
	}
}

func TestInvite_EmailLimits(t *testing.T) {
	recent, old := now.Add(-invitationEmailWindow+time.Second), now.Add(-invitationEmailWindow)
	tests := []struct {
		name   string
		sent   int
		sentAt time.Time
		email  string
		want   string
	}{
		{"inviter at the limit", maxInviterInvitationEmails, recent, "dan@example.com", "you can send 50 a day"},
		{"inviter's emails older than a day", maxInviterInvitationEmails, old, "dan@example.com", ""},
		{"address at the limit", maxAddressInvitationEmails, recent, "Carol@example.com", "carol@example.com can receive 5 a day"},
		{"address under the limit", maxAddressInvitationEmails - 1, recent, "carol@example.com", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			for i := range tt.sent {
				f.addInvitation(domain.Invitation{Id: uint64(i + 1), ProjectId: 6, Email: tt.email, CreatedBy: 3, CreatedAt: tt.sentAt})
			}
			f.addInvitation(domain.Invitation{Id: 100, ProjectId: 5, Email: "carol@example.com", TokenHash: "old", CreatedBy: 3})
			access := domain.Access{ProjectId: 5, ProjectKey: "k5", Owner: true}

			_, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, Access: access, Email: "carol@example.com", RoleId: editorRoleId})
			if tt.want == "" {
				if err != nil || len(f.invitations.invitations) != tt.sent+2 {
					t.Fatalf("Invite = %v with %d invitations, want a new one", err, len(f.invitations.invitations))
				}
				return
			}
			if !errors.Is(err, domain.ErrTooManyInvitations) || !strings.HasSuffix(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %v ending in %q", err, domain.ErrTooManyInvitations, tt.want)
			}
			if len(f.invitations.invitations) != tt.sent+1 || f.invitations.invitations[100].IsDeleted {
				t.Fatalf("invitations = %d, pending %+v, want none created and the pending one kept", len(f.invitations.invitations), f.invitations.invitations[100])
			}
		})
	}
}

func TestInvite_RoleWithinTheInviterAccess(t *testing.T) {
	tests := []struct {
		name      string
		roleId    uint64
		documents []domain.PolicyDocument
		want      error
	}{
		{"a role granting what the inviter holds", editorRoleId, []domain.PolicyDocument{editorDocument()}, nil},
		{"a role granting less", viewerRoleId, []domain.PolicyDocument{editorDocument()}, nil},
		{"a role granting an environment the inviter holds", releaseRoleId, []domain.PolicyDocument{document(domain.Statement{
			Effect:    domain.ALLOW,
			Actions:   []string{domain.EnvironmentRead, domain.FlagUpdate},
			Resources: []string{"project/k5/environment/production"},
		})}, nil},
		{"a role granting every environment the inviter holds", flagEditorRoleId, []domain.PolicyDocument{document(statement(domain.ALLOW, domain.FlagUpdate, "project/k5/environment/*"))}, nil},
		{"a role granting more", editorRoleId, []domain.PolicyDocument{viewerDocument()}, domain.ErrForbidden},
		{"a role free of the inviter's DENY", editorRoleId, []domain.PolicyDocument{editorDocument(), document(statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production"))}, domain.ErrForbidden},
		{"a role granting every environment, the inviter each current one", flagEditorRoleId, []domain.PolicyDocument{document(domain.Statement{
			Effect:    domain.ALLOW,
			Actions:   []string{domain.FlagUpdate},
			Resources: []string{"project/k5/environment/production", "project/k5/environment/staging"},
		})}, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			access := domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: tt.documents}
			_, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, Access: access, Email: "carol@example.com", RoleId: tt.roleId})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if created := len(f.invitations.invitations); (tt.want == nil) != (created == 1) {
				t.Fatalf("created %d invitations, want one only when allowed", created)
			}
		})
	}
}

func TestListInvitationRoles(t *testing.T) {
	visible := []uint64{ownerRoleId, editorRoleId, viewerRoleId, releaseRoleId, flagEditorRoleId}
	tests := []struct {
		name   string
		access domain.Access
		want   []uint64
	}{
		{"an owner", domain.Access{ProjectId: 5, ProjectKey: "k5", Owner: true}, visible},
		{"an editor", domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: []domain.PolicyDocument{editorDocument()}}, []uint64{editorRoleId, viewerRoleId, releaseRoleId, flagEditorRoleId}},
		{"a viewer", domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: []domain.PolicyDocument{viewerDocument()}}, []uint64{viewerRoleId}},
		{"an editor denied flags in production", domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: []domain.PolicyDocument{
			editorDocument(), document(statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production")),
		}}, []uint64{viewerRoleId}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			listed, err := f.svc.ListRoles(context.Background(), domain.ListInvitationRolesQuery{Access: tt.access, Page: domain.PageRequest{Limit: 50}})
			if err != nil {
				t.Fatalf("ListRoles: %v", err)
			}
			ids := make([]uint64, 0, len(listed.Items))
			for _, role := range listed.Items {
				ids = append(ids, role.Id)
			}
			if !slices.Equal(ids, tt.want) {
				t.Fatalf("ListRoles = %v, want %v", ids, tt.want)
			}

			for _, roleId := range visible {
				command := domain.InviteMemberCommand{UserId: 3, Access: tt.access, Email: fmt.Sprintf("invitee-%d@example.com", roleId), RoleId: roleId}
				_, _, err := f.svc.Invite(context.Background(), command)
				if (err == nil) != slices.Contains(ids, roleId) {
					t.Fatalf("Invite with role %d = %v, but ListRoles listed %v", roleId, err, ids)
				}
			}
		})
	}
}

func TestAcceptInvitation(t *testing.T) {
	f := newInvitationFixture()
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: releaseRoleId, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})
	command := domain.AcceptInvitationCommand{UserId: 9, Email: "Bob@example.com", Token: "token"}

	project, added, err := f.accept(command)
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if project.Id != 5 || !added {
		t.Fatalf("project = %+v, added = %t, want project 5 and the user added to its organization", project, added)
	}
	if accepted := f.invitations.invitations[1]; accepted.AcceptedAt == nil || !accepted.AcceptedAt.Equal(now) || *accepted.UpdatedBy != 9 {
		t.Fatalf("invitation = %+v, want it accepted now by user 9", accepted)
	}
	member := domain.ProjectMember{Id: 1, ProjectId: 5, UserId: 9, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(f.access.members, []domain.ProjectMember{member}) {
		t.Fatalf("members = %+v, want [%+v]", f.access.members, member)
	}
	set := roleSet{MemberId: 1, RoleIds: []uint64{releaseRoleId}, SetBy: 3, SetAt: now}
	if !reflect.DeepEqual(f.access.roleSets, []roleSet{set}) {
		t.Fatalf("role sets = %+v, want [%+v]", f.access.roleSets, set)
	}
	organizationMember := domain.OrganizationMember{Id: 1, OrganizationId: 4, UserId: 9, Role: domain.MEMBER, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(f.organizations.members, []domain.OrganizationMember{organizationMember}) {
		t.Fatalf("organization members = %+v, want [%+v]", f.organizations.members, organizationMember)
	}

	if _, _, err := f.accept(command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Accept err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAcceptInvitation_KeepsAnOrganizationRole(t *testing.T) {
	f := newInvitationFixture()
	f.organizations.addMember(4, 9, domain.ADMIN)
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: viewerRoleId, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})

	_, added, err := f.accept(domain.AcceptInvitationCommand{UserId: 9, Email: "bob@example.com", Token: "token"})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if added {
		t.Fatal("added = true, want false for an existing organization member")
	}
	if len(f.organizations.members) != 1 || f.organizations.members[0].Role != domain.ADMIN {
		t.Fatalf("organization members = %+v, want user 9 still the only one, as ADMIN", f.organizations.members)
	}
}

func TestAcceptInvitation_Rejected(t *testing.T) {
	valid := domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: editorRoleId, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3}
	expired, revoked, retired := valid, valid, valid
	expired.ExpiresAt = now
	revoked.IsDeleted = true
	retired.RoleId = 22

	tests := []struct {
		name       string
		invitation domain.Invitation
		token      string
		email      string
		member     bool
		want       error
	}{
		{"unknown token", valid, "other", "bob@example.com", false, domain.ErrNotFound},
		{"expired", expired, "token", "bob@example.com", false, domain.ErrNotFound},
		{"revoked", revoked, "token", "bob@example.com", false, domain.ErrNotFound},
		{"another email", valid, "token", "carol@example.com", false, domain.ErrForbidden},
		{"deleted role", retired, "token", "bob@example.com", false, domain.ErrNotFound},
		{"already a member", valid, "token", "bob@example.com", true, domain.ErrAlreadyMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			f.addInvitation(tt.invitation)
			if tt.member {
				f.access.addMember(5, 9, viewerRoleId)
			}
			before := len(f.access.members)
			_, _, err := f.accept(domain.AcceptInvitationCommand{UserId: 9, Email: tt.email, Token: tt.token})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.members) != before || len(f.access.roleSets) != 0 {
				t.Fatalf("members = %+v, role sets = %+v, want no new membership", f.access.members, f.access.roleSets)
			}
		})
	}
}

func TestRevokeInvitation(t *testing.T) {
	f := newInvitationFixture()
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com"})
	f.addInvitation(domain.Invitation{Id: 2, ProjectId: 6, Email: "bob@example.com"})

	revoked, err := f.svc.Revoke(context.Background(), domain.RevokeInvitationCommand{UserId: 3, ProjectId: 5, InvitationId: 1})
	if err != nil || revoked.Id != 1 || revoked.Email != "bob@example.com" {
		t.Fatalf("Revoke = %+v, %v, want invitation 1", revoked, err)
	}
	if revoked := f.invitations.invitations[1]; !revoked.IsDeleted || *revoked.UpdatedBy != 3 {
		t.Fatalf("invitation = %+v, want it deleted by user 3", revoked)
	}

	for _, id := range []uint64{1, 2} {
		_, err := f.svc.Revoke(context.Background(), domain.RevokeInvitationCommand{UserId: 3, ProjectId: 5, InvitationId: id})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Revoke invitation %d err = %v, want %v", id, err, domain.ErrNotFound)
		}
	}
}

func TestListInvitationRoles_EndsAPageAtTheCheckBudget(t *testing.T) {
	const statements, resources, rolePolicies = 20, 20, 10
	patterns := rolePolicies * statements * resources
	environmentCount := maxRoleCheckTests/(2*patterns) - 1
	environments := &fakeEnvironments{environments: map[uint64]domain.Environment{}}
	for i := range environmentCount {
		environments.environments[uint64(i+1)] = domain.Environment{Id: uint64(i + 1), ProjectId: 5, Key: fmt.Sprintf("env-%d", i)}
	}
	roles := builtInRoles()
	roles.policies = map[uint64][]uint64{ownerRoleId: {1}, editorRoleId: {2}, viewerRoleId: {3}}
	policies := builtInPolicies()
	heavyRoleIds := []uint64{30, 31}
	for _, roleId := range heavyRoleIds {
		roles.roles = append(roles.roles, domain.Role{Id: roleId, ProjectId: new(uint64(5)), Name: fmt.Sprintf("Heavy %d", roleId)})
		for p := range rolePolicies {
			var document domain.PolicyDocument
			document.Schema = domain.PolicySchema
			for s := range statements {
				statement := domain.Statement{Effect: domain.ALLOW, Actions: []string{domain.FlagUpdate}}
				for r := range resources {
					statement.Resources = append(statement.Resources, fmt.Sprintf("project/k5/environment/unused-%d-%d-%d-*", p, s, r))
				}
				document.Statements = append(document.Statements, statement)
			}
			policyId := roleId*100 + uint64(p)
			policies.policies = append(policies.policies, domain.Policy{Id: policyId, ProjectId: new(uint64(5)), Document: document})
			roles.policies[roleId] = append(roles.policies[roleId], policyId)
		}
	}
	svc := NewInvitationDomainService(nil, nil, nil, environments, nil, roles, policies, nil, nil)
	list := func(access domain.Access, cursor uint64) ([]uint64, *uint64) {
		listed, err := svc.ListRoles(context.Background(), domain.ListInvitationRolesQuery{Access: access, Page: domain.PageRequest{Cursor: cursor, Limit: 50}})
		if err != nil {
			t.Fatalf("ListRoles from %d: %v", cursor, err)
		}
		ids := []uint64{}
		for _, role := range listed.Items {
			ids = append(ids, role.Id)
		}
		return ids, listed.NextCursor
	}

	editor := domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: []domain.PolicyDocument{editorDocument()}}
	ids, cursor := list(editor, 0)
	if want := []uint64{editorRoleId, viewerRoleId, heavyRoleIds[0]}; !slices.Equal(ids, want) || cursor == nil || *cursor != heavyRoleIds[0] {
		t.Fatalf("first page = %v with cursor %v, want %v with cursor %d", ids, cursor, want, heavyRoleIds[0])
	}
	ids, cursor = list(editor, *cursor)
	if want := []uint64{heavyRoleIds[1]}; !slices.Equal(ids, want) || cursor != nil {
		t.Fatalf("second page = %v with cursor %v, want %v and no cursor", ids, cursor, want)
	}

	owner := domain.Access{ProjectId: 5, ProjectKey: "k5", Owner: true}
	if ids, cursor := list(owner, 0); len(ids) != 5 || cursor != nil {
		t.Fatalf("owner's page = %v with cursor %v, want every role and no cursor", ids, cursor)
	}
}

func TestListInvitationRoles_StopsWhenCancelled(t *testing.T) {
	f := newInvitationFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	access := domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: []domain.PolicyDocument{editorDocument()}}
	_, err := f.svc.ListRoles(ctx, domain.ListInvitationRolesQuery{Access: access, Page: domain.PageRequest{Limit: 50}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ListRoles after a cancel = %v, want %v", err, context.Canceled)
	}
}

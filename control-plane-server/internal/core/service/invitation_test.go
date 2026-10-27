package service

import (
	"context"
	"errors"
	"reflect"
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

func (f *fakeInvitations) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type invitationFixture struct {
	svc           *InvitationDomainService
	invitations   *fakeInvitations
	access        *fakeAccess
	organizations *fakeOrganizations
}

func newInvitationFixture() invitationFixture {
	f := invitationFixture{
		invitations:   &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		access:        &fakeAccess{accesses: map[uint64]domain.Access{5: {ProjectId: 5, Owner: true}}},
		organizations: newFakeOrganizations(),
	}
	projects := &fakeProjects{projects: map[uint64]domain.Project{5: {Id: 5, Name: "Checkout", OrganizationId: 4}}}
	users := &fakeUsers{users: map[uint64]domain.User{9: {Id: 9, Name: "Bob", Email: "bob@example.com"}}}
	roles := builtInRoles()
	roles.roles = append(roles.roles,
		domain.Role{Id: releaseRoleId, ProjectId: new(uint64(5)), Name: "Release manager"},
		domain.Role{Id: 21, ProjectId: new(uint64(6)), Name: "Auditor"},
		domain.Role{Id: 22, ProjectId: new(uint64(5)), Name: "Retired", IsDeleted: true},
	)
	f.svc = NewInvitationDomainService(f.invitations, projects, users, roles, f.access, f.organizations)
	f.svc.now = func() time.Time { return now }
	return f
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
			f.access.accesses[5] = domain.Access{ProjectId: 5, Owner: tt.owner}
			f.access.addMember(6, 9, editorRoleId)
			f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", TokenHash: "old"})

			invitation, token, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, ProjectId: 5, Email: " Bob@Example.com ", RoleId: tt.roleId})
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

func TestInvite_OwnerChecksTheInviter(t *testing.T) {
	f := newInvitationFixture()
	if _, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, ProjectId: 5, Email: "carol@example.com", RoleId: ownerRoleId}); err != nil {
		t.Fatalf("Invite: %v", err)
	}
	if f.access.accessArgs != [2]uint64{3, 5} {
		t.Fatalf("FindAccess args = %v, want user 3, project 5", f.access.accessArgs)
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
			f.access.accesses[5] = domain.Access{ProjectId: 5, Owner: tt.owner}
			if tt.member {
				f.access.addMember(5, 9, viewerRoleId)
			}
			_, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, ProjectId: 5, Email: tt.email, RoleId: tt.roleId})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.invitations.invitations) != 0 {
				t.Fatalf("created %d invitations, want none", len(f.invitations.invitations))
			}
		})
	}
}

func TestAcceptInvitation(t *testing.T) {
	f := newInvitationFixture()
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: releaseRoleId, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})
	command := domain.AcceptInvitationCommand{UserId: 9, Email: "Bob@example.com", Token: "token"}

	project, err := f.svc.Accept(context.Background(), command)
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if project.Id != 5 {
		t.Fatalf("project = %+v, want project 5", project)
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

	if _, err := f.svc.Accept(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Accept err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAcceptInvitation_KeepsAnOrganizationRole(t *testing.T) {
	f := newInvitationFixture()
	f.organizations.addMember(4, 9, domain.ADMIN)
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: viewerRoleId, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})

	if _, err := f.svc.Accept(context.Background(), domain.AcceptInvitationCommand{UserId: 9, Email: "bob@example.com", Token: "token"}); err != nil {
		t.Fatalf("Accept: %v", err)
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
			_, err := f.svc.Accept(context.Background(), domain.AcceptInvitationCommand{UserId: 9, Email: tt.email, Token: tt.token})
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

	if err := f.svc.Revoke(context.Background(), domain.RevokeInvitationCommand{UserId: 3, ProjectId: 5, InvitationId: 1}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if revoked := f.invitations.invitations[1]; !revoked.IsDeleted || *revoked.UpdatedBy != 3 {
		t.Fatalf("invitation = %+v, want it deleted by user 3", revoked)
	}

	for _, id := range []uint64{1, 2} {
		err := f.svc.Revoke(context.Background(), domain.RevokeInvitationCommand{UserId: 3, ProjectId: 5, InvitationId: id})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Revoke invitation %d err = %v, want %v", id, err, domain.ErrNotFound)
		}
	}
}

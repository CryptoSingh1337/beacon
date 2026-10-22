package service

import (
	"context"
	"errors"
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

func (f *fakeInvitations) FindPendingByProject(_ context.Context, _ uint64) ([]domain.PendingInvitation, error) {
	return nil, nil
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

func (f *fakeInvitations) DeletePendingByEmail(_ context.Context, projectId uint64, email string, deletedBy uint64) error {
	for id, invitation := range f.invitations {
		if pending(invitation) && invitation.ProjectId == projectId && strings.EqualFold(invitation.Email, email) {
			invitation.IsDeleted, invitation.UpdatedBy = true, &deletedBy
			f.invitations[id] = invitation
		}
	}
	return nil
}

func (f *fakeInvitations) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type invitationFixture struct {
	svc         *InvitationDomainService
	invitations *fakeInvitations
	users       *fakeUsers
	access      *fakeAccess
}

func newInvitationFixture() invitationFixture {
	f := invitationFixture{
		invitations: &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		users:       &fakeUsers{users: map[uint64]domain.User{9: {Id: 9, Name: "Bob", Email: "bob@example.com"}}},
		access:      &fakeAccess{},
	}
	projects := &fakeProjects{projects: map[uint64]domain.Project{5: {Id: 5, Name: "Checkout"}}}
	roles := fakeRoles{domain.EditorRole: {Id: 8, Name: domain.EditorRole}}
	f.svc = NewInvitationDomainService(f.invitations, projects, f.users, roles, f.access)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f invitationFixture) addInvitation(invitation domain.Invitation) {
	f.invitations.invitations[invitation.Id] = invitation
	f.invitations.nextId = max(f.invitations.nextId, invitation.Id)
}

func TestInvite(t *testing.T) {
	f := newInvitationFixture()
	f.access.assigned = []domain.UserSubjectRole{{UserId: 9, SubjectType: domain.PROJECT, SubjectId: 6}}
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", TokenHash: "old"})

	invitation, token, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, ProjectId: 5, Email: " Bob@Example.com ", Role: domain.EditorRole})
	if err != nil {
		t.Fatalf("Invite: %v", err)
	}
	if invitation.Id != 2 || invitation.Email != "bob@example.com" || !invitation.ExpiresAt.Equal(now.Add(7*24*time.Hour)) {
		t.Fatalf("invitation = %+v, want invitation 2 to bob@example.com expiring in 7 days", invitation)
	}
	want := domain.Invitation{Id: 2, ProjectId: 5, Email: "bob@example.com", RoleId: 8, TokenHash: hashToken(token), ExpiresAt: now.Add(invitationLifetime), CreatedBy: 3, CreatedAt: now}
	if token == "" || f.invitations.invitations[2] != want {
		t.Fatalf("stored = %+v with token %q, want %+v", f.invitations.invitations[2], token, want)
	}
	if replaced := f.invitations.invitations[1]; !replaced.IsDeleted || *replaced.UpdatedBy != 3 {
		t.Fatalf("previous invitation = %+v, want it deleted by user 3", replaced)
	}
}

func TestInvite_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		role     string
		assigned []domain.UserSubjectRole
		want     error
	}{
		{"invalid email", "not-an-email", domain.EditorRole, nil, domain.ErrInvalidInput},
		{"unknown role", "carol@example.com", "ADMIN", nil, domain.ErrInvalidInput},
		{"already a member", "BOB@example.com", domain.EditorRole, []domain.UserSubjectRole{{UserId: 9, SubjectType: domain.PROJECT, SubjectId: 5}}, domain.ErrAlreadyMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			f.access.assigned = tt.assigned
			_, _, err := f.svc.Invite(context.Background(), domain.InviteMemberCommand{UserId: 3, ProjectId: 5, Email: tt.email, Role: tt.role})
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
	f.addInvitation(domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: 8, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})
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
	want := domain.UserSubjectRole{Id: 1, UserId: 9, RoleId: 8, SubjectId: 5, SubjectType: domain.PROJECT, CreatedBy: 3, CreatedAt: now}
	if !slices.Equal(f.access.assigned, []domain.UserSubjectRole{want}) {
		t.Fatalf("assigned = %+v, want [%+v]", f.access.assigned, want)
	}

	if _, err := f.svc.Accept(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Accept err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAcceptInvitation_Rejected(t *testing.T) {
	valid := domain.Invitation{Id: 1, ProjectId: 5, Email: "bob@example.com", RoleId: 8, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3}
	expired, revoked := valid, valid
	expired.ExpiresAt = now
	revoked.IsDeleted = true
	member := []domain.UserSubjectRole{{UserId: 9, SubjectType: domain.PROJECT, SubjectId: 5}}

	tests := []struct {
		name       string
		invitation domain.Invitation
		token      string
		email      string
		assigned   []domain.UserSubjectRole
		want       error
	}{
		{"unknown token", valid, "other", "bob@example.com", nil, domain.ErrNotFound},
		{"expired", expired, "token", "bob@example.com", nil, domain.ErrNotFound},
		{"revoked", revoked, "token", "bob@example.com", nil, domain.ErrNotFound},
		{"another email", valid, "token", "carol@example.com", nil, domain.ErrForbidden},
		{"already a member", valid, "token", "bob@example.com", member, domain.ErrAlreadyMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newInvitationFixture()
			f.addInvitation(tt.invitation)
			f.access.assigned = tt.assigned
			_, err := f.svc.Accept(context.Background(), domain.AcceptInvitationCommand{UserId: 9, Email: tt.email, Token: tt.token})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.assigned) != len(tt.assigned) {
				t.Fatalf("assigned = %+v, want no new role", f.access.assigned)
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

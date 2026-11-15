package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeOrganizationInvitations struct {
	invitations          map[uint64]domain.OrganizationInvitation
	nextId               uint64
	deletedOrganizations []uint64
}

func newFakeOrganizationInvitations() *fakeOrganizationInvitations {
	return &fakeOrganizationInvitations{invitations: map[uint64]domain.OrganizationInvitation{}}
}

func pendingInOrganization(invitation domain.OrganizationInvitation) bool {
	return invitation.AcceptedAt == nil && !invitation.IsDeleted
}

func (f *fakeOrganizationInvitations) Create(_ context.Context, invitation domain.OrganizationInvitation) (domain.PendingOrganizationInvitation, error) {
	f.nextId++
	invitation.Id = f.nextId
	f.invitations[invitation.Id] = invitation
	return domain.PendingOrganizationInvitation{
		Id:             invitation.Id,
		OrganizationId: invitation.OrganizationId,
		Email:          invitation.Email,
		Role:           invitation.Role,
		ExpiresAt:      invitation.ExpiresAt,
		CreatedAt:      invitation.CreatedAt,
	}, nil
}

func (f *fakeOrganizationInvitations) FindPendingByOrganization(context.Context, uint64, domain.PageRequest) (domain.Page[domain.PendingOrganizationInvitation], error) {
	return domain.Page[domain.PendingOrganizationInvitation]{}, nil
}

func (f *fakeOrganizationInvitations) FindPendingByTokenHash(_ context.Context, tokenHash string) (domain.OrganizationInvitation, error) {
	for _, invitation := range f.invitations {
		if pendingInOrganization(invitation) && invitation.TokenHash == tokenHash {
			return invitation, nil
		}
	}
	return domain.OrganizationInvitation{}, domain.ErrNotFound
}

func (f *fakeOrganizationInvitations) CountSentBy(_ context.Context, userId uint64, since time.Time) (int, error) {
	count := 0
	for _, invitation := range f.invitations {
		if invitation.CreatedBy == userId && invitation.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (f *fakeOrganizationInvitations) CountSentTo(_ context.Context, email string, since time.Time) (int, error) {
	count := 0
	for _, invitation := range f.invitations {
		if strings.EqualFold(invitation.Email, email) && invitation.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (f *fakeOrganizationInvitations) Accept(_ context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.OrganizationInvitation, error) {
	invitation, ok := f.invitations[id]
	if !ok || !pendingInOrganization(invitation) {
		return domain.OrganizationInvitation{}, domain.ErrNotFound
	}
	invitation.AcceptedAt, invitation.UpdatedBy = &acceptedAt, &acceptedBy
	f.invitations[id] = invitation
	return invitation, nil
}

func (f *fakeOrganizationInvitations) Delete(_ context.Context, organizationId uint64, id uint64, deletedBy uint64) (domain.OrganizationInvitation, error) {
	invitation, ok := f.invitations[id]
	if !ok || !pendingInOrganization(invitation) || invitation.OrganizationId != organizationId {
		return domain.OrganizationInvitation{}, domain.ErrNotFound
	}
	invitation.IsDeleted, invitation.UpdatedBy = true, &deletedBy
	f.invitations[id] = invitation
	return invitation, nil
}

func (f *fakeOrganizationInvitations) DeletePendingByEmail(_ context.Context, organizationId uint64, email string, deletedBy uint64) ([]uint64, error) {
	var revoked []uint64
	for id, invitation := range f.invitations {
		if pendingInOrganization(invitation) && invitation.OrganizationId == organizationId && strings.EqualFold(invitation.Email, email) {
			invitation.IsDeleted, invitation.UpdatedBy = true, &deletedBy
			f.invitations[id] = invitation
			revoked = append(revoked, invitation.Id)
		}
	}
	return revoked, nil
}

func (f *fakeOrganizationInvitations) DeleteByOrganization(_ context.Context, organizationId uint64, _ uint64) error {
	f.deletedOrganizations = append(f.deletedOrganizations, organizationId)
	return nil
}

type organizationInvitationFixture struct {
	svc                *OrganizationInvitationDomainService
	invitations        *fakeOrganizationInvitations
	projectInvitations *fakeInvitations
	organizations      *fakeOrganizations
}

func (f organizationInvitationFixture) accept(command domain.AcceptOrganizationInvitationCommand) (domain.Organization, error) {
	invitation, err := f.svc.FindAcceptable(context.Background(), command)
	if err != nil {
		return domain.Organization{}, err
	}
	return f.svc.Accept(context.Background(), invitation, command.UserId)
}

func newOrganizationInvitationFixture() organizationInvitationFixture {
	f := organizationInvitationFixture{
		invitations:        newFakeOrganizationInvitations(),
		projectInvitations: &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		organizations:      newFakeOrganizations(),
	}
	f.organizations.organizations[4] = domain.Organization{Id: 4, Key: "acme", Name: "Acme"}
	f.organizations.addMember(4, 3, domain.OWNER)
	f.organizations.addMember(4, 5, domain.ADMIN)
	users := &fakeUsers{users: map[uint64]domain.User{
		3: {Id: 3, Name: "Alice", Email: "alice@example.com"},
		5: {Id: 5, Name: "Erin", Email: "erin@example.com"},
		9: {Id: 9, Name: "Bob", Email: "bob@example.com"},
	}}
	f.svc = NewOrganizationInvitationDomainService(f.invitations, f.projectInvitations, f.organizations, users)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f organizationInvitationFixture) addInvitation(invitation domain.OrganizationInvitation) {
	f.invitations.invitations[invitation.Id] = invitation
	f.invitations.nextId = max(f.invitations.nextId, invitation.Id)
}

func TestInviteToOrganization(t *testing.T) {
	tests := []struct {
		name   string
		userId uint64
		role   domain.OrganizationRole
	}{
		{"member by an admin", 5, domain.MEMBER},
		{"admin by an admin", 5, domain.ADMIN},
		{"owner by an owner", 3, domain.OWNER},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationInvitationFixture()
			f.addInvitation(domain.OrganizationInvitation{Id: 1, OrganizationId: 4, Email: "bob@example.com", TokenHash: "old"})

			command := domain.InviteOrganizationMemberCommand{UserId: tt.userId, OrganizationId: 4, Email: " Bob@Example.com ", Role: tt.role}
			invitation, token, err := f.svc.Invite(context.Background(), command)
			if err != nil {
				t.Fatalf("Invite: %v", err)
			}
			if invitation.Id != 2 {
				t.Fatalf("invitation = %+v, want invitation 2", invitation)
			}
			want := domain.OrganizationInvitation{Id: 2, OrganizationId: 4, Email: "bob@example.com", Role: tt.role, TokenHash: hashToken(token), ExpiresAt: now.Add(7 * 24 * time.Hour), CreatedBy: tt.userId, CreatedAt: now}
			if token == "" || f.invitations.invitations[2] != want {
				t.Fatalf("stored = %+v with token %q, want %+v", f.invitations.invitations[2], token, want)
			}
			if replaced := f.invitations.invitations[1]; !replaced.IsDeleted || *replaced.UpdatedBy != tt.userId {
				t.Fatalf("previous invitation = %+v, want it deleted by user %d", replaced, tt.userId)
			}
		})
	}
}

func TestInviteToOrganization_Rejected(t *testing.T) {
	tests := []struct {
		name   string
		userId uint64
		email  string
		role   domain.OrganizationRole
		member bool
		want   error
	}{
		{"invalid email", 3, "not-an-email", domain.MEMBER, false, domain.ErrInvalidInput},
		{"unknown role", 3, "carol@example.com", "VIEWER", false, domain.ErrInvalidInput},
		{"owner by an admin", 5, "carol@example.com", domain.OWNER, false, domain.ErrForbidden},
		{"already a member", 3, "BOB@example.com", domain.ADMIN, true, domain.ErrAlreadyOrganizationMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationInvitationFixture()
			if tt.member {
				f.organizations.addMember(4, 9, domain.MEMBER)
			}
			command := domain.InviteOrganizationMemberCommand{UserId: tt.userId, OrganizationId: 4, Email: tt.email, Role: tt.role}
			if _, _, err := f.svc.Invite(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.invitations.invitations) != 0 {
				t.Fatalf("created %d invitations, want none", len(f.invitations.invitations))
			}
		})
	}
}

func TestInviteToOrganization_SharedEmailLimit(t *testing.T) {
	f := newOrganizationInvitationFixture()
	half := maxInviterInvitationEmails / 2
	for i := range half {
		id := uint64(i + 1)
		f.projectInvitations.invitations[id] = domain.Invitation{Id: id, ProjectId: 6, Email: "dan@example.com", CreatedBy: 5, CreatedAt: now.Add(-time.Hour)}
		f.addInvitation(domain.OrganizationInvitation{Id: id, OrganizationId: 7, Email: "dan@example.com", CreatedBy: 5, CreatedAt: now.Add(-time.Hour)})
	}

	command := domain.InviteOrganizationMemberCommand{UserId: 5, OrganizationId: 4, Email: "carol@example.com", Role: domain.MEMBER}
	_, _, err := f.svc.Invite(context.Background(), command)
	if !errors.Is(err, domain.ErrTooManyInvitations) || !strings.HasSuffix(err.Error(), "you can send 50 a day") {
		t.Fatalf("err = %v, want %v for %d project and %d organization invitations", err, domain.ErrTooManyInvitations, half, half)
	}
	if len(f.invitations.invitations) != half {
		t.Fatalf("organization invitations = %d, want %d and none created", len(f.invitations.invitations), half)
	}
}

func TestAcceptOrganizationInvitation(t *testing.T) {
	f := newOrganizationInvitationFixture()
	f.addInvitation(domain.OrganizationInvitation{Id: 1, OrganizationId: 4, Email: "bob@example.com", Role: domain.ADMIN, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3})
	command := domain.AcceptOrganizationInvitationCommand{UserId: 9, Email: "Bob@example.com", Token: "token"}

	organization, err := f.accept(command)
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if organization.Id != 4 {
		t.Fatalf("organization = %+v, want organization 4", organization)
	}
	if accepted := f.invitations.invitations[1]; accepted.AcceptedAt == nil || !accepted.AcceptedAt.Equal(now) || *accepted.UpdatedBy != 9 {
		t.Fatalf("invitation = %+v, want it accepted now by user 9", accepted)
	}
	member, err := f.organizations.FindMember(context.Background(), 4, 9)
	if err != nil || member.Role != domain.ADMIN || member.CreatedBy != 3 || !member.CreatedAt.Equal(now) {
		t.Fatalf("member = %+v, %v, want an admin added now by user 3", member, err)
	}

	if _, err := f.accept(command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Accept err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAcceptOrganizationInvitation_Rejected(t *testing.T) {
	valid := domain.OrganizationInvitation{Id: 1, OrganizationId: 4, Email: "bob@example.com", Role: domain.MEMBER, TokenHash: hashToken("token"), ExpiresAt: now.Add(time.Hour), CreatedBy: 3}
	expired, revoked := valid, valid
	expired.ExpiresAt = now
	revoked.IsDeleted = true

	tests := []struct {
		name       string
		invitation domain.OrganizationInvitation
		token      string
		email      string
		member     bool
		want       error
	}{
		{"unknown token", valid, "other", "bob@example.com", false, domain.ErrNotFound},
		{"expired", expired, "token", "bob@example.com", false, domain.ErrNotFound},
		{"revoked", revoked, "token", "bob@example.com", false, domain.ErrNotFound},
		{"another email", valid, "token", "carol@example.com", false, domain.ErrForbidden},
		{"already a member", valid, "token", "bob@example.com", true, domain.ErrAlreadyOrganizationMember},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationInvitationFixture()
			f.addInvitation(tt.invitation)
			if tt.member {
				f.organizations.addMember(4, 9, domain.MEMBER)
			}
			before := len(f.organizations.members)
			_, err := f.accept(domain.AcceptOrganizationInvitationCommand{UserId: 9, Email: tt.email, Token: tt.token})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.organizations.members) != before {
				t.Fatalf("members = %+v, want no new membership", f.organizations.members)
			}
		})
	}
}

func TestRevokeOrganizationInvitation(t *testing.T) {
	f := newOrganizationInvitationFixture()
	f.addInvitation(domain.OrganizationInvitation{Id: 1, OrganizationId: 4, Email: "bob@example.com"})
	f.addInvitation(domain.OrganizationInvitation{Id: 2, OrganizationId: 6, Email: "bob@example.com"})

	invitation, err := f.svc.Revoke(context.Background(), domain.RevokeOrganizationInvitationCommand{UserId: 3, OrganizationId: 4, InvitationId: 1})
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if invitation.Id != 1 || invitation.Email != "bob@example.com" {
		t.Fatalf("revoked = %+v, want invitation 1 to bob@example.com", invitation)
	}
	if revoked := f.invitations.invitations[1]; !revoked.IsDeleted || *revoked.UpdatedBy != 3 {
		t.Fatalf("invitation = %+v, want it deleted by user 3", revoked)
	}
	for _, id := range []uint64{1, 2} {
		_, err := f.svc.Revoke(context.Background(), domain.RevokeOrganizationInvitationCommand{UserId: 3, OrganizationId: 4, InvitationId: id})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Revoke invitation %d err = %v, want %v", id, err, domain.ErrNotFound)
		}
	}
}

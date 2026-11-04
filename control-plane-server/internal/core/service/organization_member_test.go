package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type organizationMemberFixture struct {
	svc           *OrganizationMemberDomainService
	organizations *fakeOrganizations
	access        *fakeAccess
	users         *fakeUsers
}

type organizationMembership struct {
	userId uint64
	role   domain.OrganizationRole
}

func newOrganizationMemberFixture(memberships ...organizationMembership) organizationMemberFixture {
	f := organizationMemberFixture{organizations: newFakeOrganizations(), access: &fakeAccess{}, users: &fakeUsers{users: map[uint64]domain.User{}}}
	f.organizations.organizations[4] = domain.Organization{Id: 4, Key: "acme"}
	for _, m := range memberships {
		f.organizations.addMember(4, m.userId, m.role)
		f.users.users[m.userId] = domain.User{Id: m.userId, Name: fmt.Sprintf("User %d", m.userId)}
	}
	f.svc = NewOrganizationMemberDomainService(f.organizations, f.access, f.users)
	return f
}

func orgMember(userId uint64, role domain.OrganizationRole) organizationMembership {
	return organizationMembership{userId: userId, role: role}
}

func TestSetOrganizationMemberRole(t *testing.T) {
	tests := []struct {
		name        string
		memberships []organizationMembership
		userId      uint64
		role        domain.OrganizationRole
		wantLocked  bool
	}{
		{"owner makes a member an admin", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER)}, 3, domain.ADMIN, false},
		{"owner makes an admin an owner", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.ADMIN)}, 3, domain.OWNER, false},
		{"owner demotes another owner", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.OWNER)}, 3, domain.MEMBER, true},
		{"admin makes a member an admin", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.MEMBER)}, 3, domain.ADMIN, false},
		{"admin demotes another admin", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.ADMIN)}, 3, domain.MEMBER, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			command := domain.SetOrganizationMemberRoleCommand{UserId: tt.userId, OrganizationId: 4, MemberId: 9, Role: tt.role}
			got, err := f.svc.SetRole(context.Background(), command)
			if err != nil {
				t.Fatalf("SetRole: %v", err)
			}
			if got.UserId != 9 || got.Role != tt.role || f.organizations.roleOf(9) != tt.role {
				t.Fatalf("member = %+v, stored role %s, want user 9 as %s", got, f.organizations.roleOf(9), tt.role)
			}
			if f.organizations.locked != tt.wantLocked {
				t.Fatalf("locked owners = %v, want %v", f.organizations.locked, tt.wantLocked)
			}
		})
	}
}

func TestSetOrganizationMemberRole_Rejected(t *testing.T) {
	tests := []struct {
		name        string
		memberships []organizationMembership
		userId      uint64
		memberId    uint64
		role        domain.OrganizationRole
		want        error
	}{
		{"unknown role", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER)}, 3, 9, "EDITOR", domain.ErrInvalidInput},
		{"not a member", []organizationMembership{orgMember(3, domain.OWNER)}, 3, 9, domain.ADMIN, domain.ErrNotFound},
		{"admin grants owner", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.MEMBER)}, 3, 9, domain.OWNER, domain.ErrForbidden},
		{"admin demotes an owner", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.OWNER)}, 3, 9, domain.MEMBER, domain.ErrForbidden},
		{"last owner demotes themselves", []organizationMembership{orgMember(9, domain.OWNER), orgMember(3, domain.ADMIN)}, 9, 9, domain.ADMIN, domain.ErrLastOrganizationOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			before := f.organizations.roleOf(tt.memberId)
			command := domain.SetOrganizationMemberRoleCommand{UserId: tt.userId, OrganizationId: 4, MemberId: tt.memberId, Role: tt.role}
			if _, err := f.svc.SetRole(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if after := f.organizations.roleOf(tt.memberId); after != before {
				t.Fatalf("role = %s, want it unchanged at %s", after, before)
			}
		})
	}
}

func TestRemoveOrganizationMember(t *testing.T) {
	tests := []struct {
		name        string
		memberships []organizationMembership
		userId      uint64
		memberId    uint64
	}{
		{"owner removes a member", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER)}, 3, 9},
		{"owner removes another owner", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.OWNER)}, 3, 9},
		{"admin removes an admin", []organizationMembership{orgMember(3, domain.OWNER), orgMember(4, domain.ADMIN), orgMember(9, domain.ADMIN)}, 4, 9},
		{"owner leaving while another owner stays", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.OWNER)}, 9, 9},
		{"member leaving", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER)}, 9, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			command := domain.RemoveOrganizationMemberCommand{UserId: tt.userId, OrganizationId: 4, MemberId: tt.memberId}
			f.access.addMember(5, tt.memberId)
			f.access.addMember(6, tt.memberId)
			user, projectIds, err := f.svc.Remove(context.Background(), command)
			if err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if user.Id != tt.memberId || user.Name != fmt.Sprintf("User %d", tt.memberId) || !slices.Equal(projectIds, []uint64{5, 6}) {
				t.Fatalf("user = %+v, project ids = %v, want user %d and projects [5 6]", user, projectIds, tt.memberId)
			}
			want := [][3]uint64{{4, tt.memberId, tt.userId}}
			if !slices.Equal(f.organizations.deletedMembers, want) || !slices.Equal(f.access.leftProjects, want) {
				t.Fatalf("deleted = %v, left projects = %v, want %v for both", f.organizations.deletedMembers, f.access.leftProjects, want)
			}
		})
	}
}

func TestRemoveOrganizationMember_Rejected(t *testing.T) {
	tests := []struct {
		name        string
		memberships []organizationMembership
		userId      uint64
		memberId    uint64
		want        error
	}{
		{"not a member", []organizationMembership{orgMember(3, domain.OWNER)}, 3, 9, domain.ErrNotFound},
		{"admin removes an owner", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.OWNER), orgMember(4, domain.OWNER)}, 3, 9, domain.ErrForbidden},
		{"last owner leaving", []organizationMembership{orgMember(9, domain.OWNER), orgMember(3, domain.ADMIN)}, 9, 9, domain.ErrLastOrganizationOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			command := domain.RemoveOrganizationMemberCommand{UserId: tt.userId, OrganizationId: 4, MemberId: tt.memberId}
			if _, _, err := f.svc.Remove(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.organizations.deletedMembers) != 0 || len(f.access.leftProjects) != 0 {
				t.Fatalf("deleted = %v, left projects = %v, want none", f.organizations.deletedMembers, f.access.leftProjects)
			}
		})
	}
}

func TestLeaveOrganization(t *testing.T) {
	f := newOrganizationMemberFixture(orgMember(3, domain.OWNER), orgMember(9, domain.ADMIN))
	f.access.addMember(5, 9)
	user, projectIds, err := f.svc.Leave(context.Background(), domain.LeaveOrganizationCommand{UserId: 9, OrganizationId: 4})
	if err != nil {
		t.Fatalf("Leave: %v", err)
	}
	if user.Id != 9 || !slices.Equal(projectIds, []uint64{5}) {
		t.Fatalf("user = %+v, project ids = %v, want user 9 and project 5", user, projectIds)
	}
	if want := [][3]uint64{{4, 9, 9}}; !slices.Equal(f.organizations.deletedMembers, want) {
		t.Fatalf("deleted = %v, want %v", f.organizations.deletedMembers, want)
	}
}

func TestLeaveOrganization_LastOwner(t *testing.T) {
	f := newOrganizationMemberFixture(orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER))
	_, _, err := f.svc.Leave(context.Background(), domain.LeaveOrganizationCommand{UserId: 3, OrganizationId: 4})
	if !errors.Is(err, domain.ErrLastOrganizationOwner) {
		t.Fatalf("err = %v, want %v", err, domain.ErrLastOrganizationOwner)
	}
	if len(f.organizations.deletedMembers) != 0 {
		t.Fatalf("deleted = %v, want none", f.organizations.deletedMembers)
	}
}

package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type organizationMemberFixture struct {
	svc           *OrganizationMemberDomainService
	organizations *fakeOrganizations
	access        *fakeAccess
}

type organizationMembership struct {
	userId uint64
	role   domain.OrganizationRole
}

func newOrganizationMemberFixture(memberships ...organizationMembership) organizationMemberFixture {
	f := organizationMemberFixture{organizations: newFakeOrganizations(), access: &fakeAccess{}}
	f.organizations.organizations[4] = domain.Organization{Id: 4, Key: "acme"}
	for _, m := range memberships {
		f.organizations.addMember(4, m.userId, m.role)
	}
	f.svc = NewOrganizationMemberDomainService(f.organizations, f.access)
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
	}{
		{"owner makes a member an admin", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.MEMBER)}, 3, domain.ADMIN},
		{"owner makes an admin an owner", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.ADMIN)}, 3, domain.OWNER},
		{"owner demotes another owner", []organizationMembership{orgMember(3, domain.OWNER), orgMember(9, domain.OWNER)}, 3, domain.MEMBER},
		{"admin makes a member an admin", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.MEMBER)}, 3, domain.ADMIN},
		{"admin demotes another admin", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.ADMIN)}, 3, domain.MEMBER},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			command := domain.SetOrganizationMemberRoleCommand{UserId: tt.userId, OrganizationId: 4, MemberId: 9, Role: tt.role}
			got, changed, err := f.svc.SetRole(context.Background(), command)
			if err != nil {
				t.Fatalf("SetRole: %v", err)
			}
			if !changed || got.UserId != 9 || got.Role != tt.role || f.organizations.roleOf(9) != tt.role {
				t.Fatalf("member = %+v, changed = %t, stored role %s, want user 9 changed to %s", got, changed, f.organizations.roleOf(9), tt.role)
			}
		})
	}
}

func TestSetOrganizationMemberRole_Unchanged(t *testing.T) {
	tests := []struct {
		name        string
		memberships []organizationMembership
		userId      uint64
		role        domain.OrganizationRole
	}{
		{"admin keeps a member a member", []organizationMembership{orgMember(1, domain.OWNER), orgMember(3, domain.ADMIN), orgMember(9, domain.MEMBER)}, 3, domain.MEMBER},
		{"the last owner keeps themselves an owner", []organizationMembership{orgMember(9, domain.OWNER), orgMember(3, domain.ADMIN)}, 9, domain.OWNER},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			command := domain.SetOrganizationMemberRoleCommand{UserId: tt.userId, OrganizationId: 4, MemberId: 9, Role: tt.role}
			got, changed, err := f.svc.SetRole(context.Background(), command)
			if err != nil || changed || got.UserId != 9 || got.Role != tt.role {
				t.Fatalf("SetRole = %+v, %t, %v, want user 9 as %s, unchanged", got, changed, err, tt.role)
			}
			for _, member := range f.organizations.members {
				if member.UpdatedBy != nil {
					t.Fatalf("member %d was written by %d, want no write", member.UserId, *member.UpdatedBy)
				}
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
		{"admin sets an owner to owner", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.OWNER)}, 3, 9, domain.OWNER, domain.ErrForbidden},
		{"last owner demotes themselves", []organizationMembership{orgMember(9, domain.OWNER), orgMember(3, domain.ADMIN)}, 9, 9, domain.ADMIN, domain.ErrLastOrganizationOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			before := f.organizations.roleOf(tt.memberId)
			command := domain.SetOrganizationMemberRoleCommand{UserId: tt.userId, OrganizationId: 4, MemberId: tt.memberId, Role: tt.role}
			if _, _, err := f.svc.SetRole(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if after := f.organizations.roleOf(tt.memberId); after != before {
				t.Fatalf("role = %s, want it unchanged at %s", after, before)
			}
		})
	}
}

func TestSetOrganizationMemberRole_PromotedMeanwhile(t *testing.T) {
	f := newOrganizationMemberFixture(orgMember(1, domain.OWNER), orgMember(3, domain.ADMIN), orgMember(9, domain.ADMIN))
	f.organizations.changeAfterRead = map[uint64]domain.OrganizationRole{9: domain.OWNER}
	command := domain.SetOrganizationMemberRoleCommand{UserId: 3, OrganizationId: 4, MemberId: 9, Role: domain.MEMBER}
	if _, _, err := f.svc.SetRole(context.Background(), command); !errors.Is(err, domain.ErrMemberChanged) {
		t.Fatalf("err = %v, want %v", err, domain.ErrMemberChanged)
	}
	if role := f.organizations.roleOf(9); role != domain.OWNER {
		t.Fatalf("role = %s, want the promotion to OWNER kept", role)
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
			member, projectIds, err := f.svc.Remove(context.Background(), command)
			if err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if member.UserId != tt.memberId || !slices.Equal(projectIds, []uint64{5, 6}) {
				t.Fatalf("member = %+v, project ids = %v, want user %d and projects [5 6]", member, projectIds, tt.memberId)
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
		promoted    map[uint64]domain.OrganizationRole
		want        error
	}{
		{"not a member", []organizationMembership{orgMember(3, domain.OWNER)}, 3, 9, nil, domain.ErrNotFound},
		{"admin removes an owner", []organizationMembership{orgMember(3, domain.ADMIN), orgMember(9, domain.OWNER), orgMember(4, domain.OWNER)}, 3, 9, nil, domain.ErrForbidden},
		{"last owner leaving", []organizationMembership{orgMember(9, domain.OWNER), orgMember(3, domain.ADMIN)}, 9, 9, nil, domain.ErrLastOrganizationOwner},
		{"admin removes an admin being made owner", []organizationMembership{orgMember(1, domain.OWNER), orgMember(3, domain.ADMIN), orgMember(9, domain.ADMIN)}, 3, 9, map[uint64]domain.OrganizationRole{9: domain.OWNER}, domain.ErrMemberChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrganizationMemberFixture(tt.memberships...)
			f.organizations.changeAfterRead = tt.promoted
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
	member, projectIds, err := f.svc.Leave(context.Background(), domain.LeaveOrganizationCommand{UserId: 9, OrganizationId: 4})
	if err != nil {
		t.Fatalf("Leave: %v", err)
	}
	if member.UserId != 9 || !slices.Equal(projectIds, []uint64{5}) {
		t.Fatalf("member = %+v, project ids = %v, want user 9 and project 5", member, projectIds)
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

func TestSoleOwner(t *testing.T) {
	f := newOrganizationMemberFixture()
	f.organizations.addMember(1, 3, domain.OWNER)
	f.organizations.addMember(1, 9, domain.ADMIN)
	f.organizations.addMember(2, 3, domain.OWNER)
	f.organizations.addMember(2, 9, domain.OWNER)
	f.organizations.addMember(5, 9, domain.OWNER)
	f.organizations.addMember(5, 3, domain.ADMIN)
	f.organizations.addMember(6, 9, domain.OWNER)
	f.organizations.addMember(6, 3, domain.MEMBER)
	f.organizations.addMember(7, 3, domain.OWNER)
	f.organizations.addMember(8, 9, domain.OWNER)
	tests := []struct {
		name           string
		organizationId uint64
		want           bool
		wantErr        error
	}{
		{"the only owner", 1, true, nil},
		{"one of two owners", 2, false, nil},
		{"an admin", 5, false, nil},
		{"a member", 6, false, nil},
		{"the only member", 7, true, nil},
		{"not a member", 8, false, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.svc.SoleOwner(context.Background(), tt.organizationId, 3)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("SoleOwner = %t, %v, want %t, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestCheckMember(t *testing.T) {
	f := newOrganizationMemberFixture(orgMember(3, domain.MEMBER))
	if err := f.svc.CheckMember(context.Background(), 4, 3); err != nil {
		t.Fatalf("CheckMember of a member: %v", err)
	}
	if err := f.svc.CheckMember(context.Background(), 4, 9); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("CheckMember of a removed member err = %v, want %v", err, domain.ErrForbidden)
	}
}

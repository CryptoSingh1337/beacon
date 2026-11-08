package service

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type memberFixture struct {
	svc    *MemberDomainService
	access *fakeAccess
}

type membership struct {
	userId  uint64
	roleIds []uint64
}

func newMemberFixture(memberships ...membership) memberFixture {
	f := memberFixture{access: &fakeAccess{}}
	for _, m := range memberships {
		f.access.addMember(5, m.userId, m.roleIds...)
	}
	roles := builtInRoles()
	roles.roles = append(roles.roles,
		domain.Role{Id: releaseRoleId, ProjectId: new(uint64(5)), Name: "Release manager"},
		domain.Role{Id: 21, ProjectId: new(uint64(6)), Name: "Auditor"},
	)
	projects := &fakeProjects{projects: map[uint64]domain.Project{5: {Id: 5, Key: "checkout"}}}
	f.svc = NewMemberDomainService(f.access, roles, projects)
	f.svc.now = func() time.Time { return now }
	return f
}

func member(userId uint64, roleIds ...uint64) membership {
	return membership{userId: userId, roleIds: roleIds}
}

func (f memberFixture) rolesOf(t *testing.T, userId uint64) []uint64 {
	t.Helper()
	stored, err := f.access.FindProjectMember(context.Background(), 5, userId)
	if err != nil {
		t.Fatalf("FindProjectMember %d: %v", userId, err)
	}
	return f.access.memberRoles[stored.Id]
}

func TestSetMemberRoles(t *testing.T) {
	tests := []struct {
		name        string
		memberships []membership
		roleIds     []uint64
		wantLocked  bool
	}{
		{"editor to owner", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, []uint64{ownerRoleId}, false},
		{"owner keeps owner and gains a custom role", []membership{member(3, ownerRoleId), member(9, ownerRoleId)}, []uint64{releaseRoleId, ownerRoleId}, false},
		{"editor to a custom role and viewer", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, []uint64{releaseRoleId, viewerRoleId}, true},
		{"one of two owners to editor", []membership{member(3, ownerRoleId), member(9, ownerRoleId)}, []uint64{editorRoleId}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.memberships...)
			got, err := f.svc.SetRoles(context.Background(), domain.SetMemberRolesCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 1, RoleIds: tt.roleIds})
			if err != nil {
				t.Fatalf("SetRoles: %v", err)
			}
			if got.UserId != 9 || got.Version != 2 {
				t.Fatalf("member = %+v, want user 9 at version 2", got)
			}
			if roles := f.rolesOf(t, 9); !slices.Equal(roles, tt.roleIds) {
				t.Fatalf("roles = %v, want %v", roles, tt.roleIds)
			}
			last := f.access.roleSets[len(f.access.roleSets)-1]
			if last.SetBy != 3 || !last.SetAt.Equal(now) {
				t.Fatalf("role set = %+v, want it set by user 3 now", last)
			}
			if f.access.locked != tt.wantLocked {
				t.Fatalf("locked owners = %v, want %v", f.access.locked, tt.wantLocked)
			}
		})
	}
}

func TestSetMemberRoles_Rejected(t *testing.T) {
	tests := []struct {
		name        string
		memberships []membership
		roleIds     []uint64
		want        error
	}{
		{"no roles", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, nil, domain.ErrInvalidInput},
		{"repeated role", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, []uint64{viewerRoleId, viewerRoleId}, domain.ErrInvalidInput},
		{"unknown role", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, []uint64{viewerRoleId, 99}, domain.ErrInvalidInput},
		{"another project's role", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, []uint64{21}, domain.ErrInvalidInput},
		{"not a member", []membership{member(3, ownerRoleId)}, []uint64{viewerRoleId}, domain.ErrNotFound},
		{"last owner", []membership{member(3, editorRoleId), member(9, ownerRoleId)}, []uint64{editorRoleId}, domain.ErrLastOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.memberships...)
			before := maps.Clone(f.access.memberRoles)
			_, err := f.svc.SetRoles(context.Background(), domain.SetMemberRolesCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 1, RoleIds: tt.roleIds})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(f.access.memberRoles, before) || len(f.access.roleSets) != 0 {
				t.Fatalf("member roles = %v, want them unchanged", f.access.memberRoles)
			}
		})
	}
}

func TestSetMemberPolicy(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId))
	inline := document(statement(domain.DENY, domain.FlagDelete, "project/k5/environment/production"))

	got, err := f.svc.SetPolicy(context.Background(), domain.SetMemberPolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", MemberId: 9, Version: 1, Document: inline})
	if err != nil {
		t.Fatalf("SetPolicy: %v", err)
	}
	if got.UserId != 9 || got.Version != 2 || got.Policy == nil || !reflect.DeepEqual(*got.Policy, inline) {
		t.Fatalf("member = %+v, want user 9 at version 2 with the inline policy", got)
	}
	stored, _ := f.access.FindProjectMember(context.Background(), 5, 9)
	if stored.UpdatedBy == nil || *stored.UpdatedBy != 3 {
		t.Fatalf("stored = %+v, want it updated by user 3", stored)
	}
}

func TestSetMemberPolicy_Rejected(t *testing.T) {
	tests := []struct {
		name     string
		memberId uint64
		document domain.PolicyDocument
		want     error
	}{
		{"another project's resource", 9, document(statement(domain.DENY, domain.FlagDelete, "project/k6/environment/production")), domain.ErrInvalidInput},
		{"owner-only action", 9, document(statement(domain.ALLOW, domain.MemberManage, "*")), domain.ErrInvalidInput},
		{"not a member", 4, document(statement(domain.DENY, domain.FlagDelete, "*")), domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId))
			command := domain.SetMemberPolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", MemberId: tt.memberId, Version: 1, Document: tt.document}
			if _, err := f.svc.SetPolicy(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			for _, stored := range f.access.members {
				if stored.Policy != nil {
					t.Fatalf("member %d policy = %+v, want none", stored.UserId, stored.Policy)
				}
			}
		})
	}
}

func TestSetMember_StaleVersion(t *testing.T) {
	inline := document(statement(domain.DENY, domain.FlagDelete, "*"))
	tests := []struct {
		name string
		set  func(svc *MemberDomainService) error
	}{
		{"roles", func(svc *MemberDomainService) error {
			_, err := svc.SetRoles(context.Background(), domain.SetMemberRolesCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 2, RoleIds: []uint64{viewerRoleId}})
			return err
		}},
		{"policy", func(svc *MemberDomainService) error {
			_, err := svc.SetPolicy(context.Background(), domain.SetMemberPolicyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", MemberId: 9, Version: 2, Document: inline})
			return err
		}},
		{"policy removal with no policy", func(svc *MemberDomainService) error {
			_, _, err := svc.RemovePolicy(context.Background(), domain.RemoveMemberPolicyCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 2})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId))
			if err := tt.set(f.svc); !errors.Is(err, domain.ErrMemberChanged) {
				t.Fatalf("err = %v, want %v", err, domain.ErrMemberChanged)
			}
			stored := f.access.members[1]
			if stored.Version != 1 || stored.Policy != nil || !slices.Equal(f.rolesOf(t, 9), []uint64{editorRoleId}) {
				t.Fatalf("stored = %+v with roles %v, want it unchanged", stored, f.rolesOf(t, 9))
			}
		})
	}
}

func TestRemoveMemberPolicy(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId))
	inline := document(statement(domain.DENY, domain.FlagDelete, "*"))
	f.access.members[1].Policy = &inline

	got, removed, err := f.svc.RemovePolicy(context.Background(), domain.RemoveMemberPolicyCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 1})
	if err != nil {
		t.Fatalf("RemovePolicy: %v", err)
	}
	if !removed || got.UserId != 9 || got.Version != 2 || got.Policy != nil || f.access.members[1].Policy != nil {
		t.Fatalf("member = %+v, removed = %v, stored = %+v, want the policy removed at version 2", got, removed, f.access.members[1])
	}

	got, removed, err = f.svc.RemovePolicy(context.Background(), domain.RemoveMemberPolicyCommand{UserId: 7, ProjectId: 5, MemberId: 9, Version: 2})
	if err != nil {
		t.Fatalf("RemovePolicy with no policy: %v", err)
	}
	stored := f.access.members[1]
	if removed || got.UserId != 9 || got.Version != 2 || stored.Version != 2 || stored.UpdatedBy == nil || *stored.UpdatedBy != 3 {
		t.Fatalf("member = %+v, removed = %v, stored = %+v, want nothing changed at version 2", got, removed, stored)
	}

	_, removed, err = f.svc.RemovePolicy(context.Background(), domain.RemoveMemberPolicyCommand{UserId: 3, ProjectId: 5, MemberId: 4, Version: 1})
	if removed || !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemovePolicy of a non-member removed = %v, err = %v, want false and %v", removed, err, domain.ErrNotFound)
	}
}

func TestRemoveMemberPolicy_KeepsAPolicySavedSinceTheRead(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId))
	saved := document(statement(domain.DENY, domain.FlagDelete, "*"))
	f.access.members[1].Policy, f.access.members[1].Version = &saved, 2

	_, removed, err := f.svc.RemovePolicy(context.Background(), domain.RemoveMemberPolicyCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 1})
	if removed || !errors.Is(err, domain.ErrMemberChanged) {
		t.Fatalf("RemovePolicy removed = %v, err = %v, want false and %v", removed, err, domain.ErrMemberChanged)
	}
	stored := f.access.members[1]
	if stored.Version != 2 || stored.Policy == nil || !reflect.DeepEqual(*stored.Policy, saved) {
		t.Fatalf("stored = %+v, want the saved policy kept at version 2", stored)
	}
}

func TestRemoveMember(t *testing.T) {
	tests := []struct {
		name        string
		memberships []membership
		userId      uint64
		memberId    uint64
	}{
		{"owner removes an editor", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, 3, 9},
		{"owner removes another owner", []membership{member(3, ownerRoleId), member(9, ownerRoleId)}, 3, 9},
		{"owner leaving while another owner stays", []membership{member(3, ownerRoleId), member(9, ownerRoleId)}, 3, 3},
		{"editor removes a viewer", []membership{member(3, ownerRoleId), member(4, editorRoleId), member(9, viewerRoleId)}, 4, 9},
		{"editor leaving", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, 9, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.memberships...)
			removed, err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: tt.userId, ProjectId: 5, MemberId: tt.memberId})
			if err != nil || removed.UserId != tt.memberId {
				t.Fatalf("Remove = %+v, %v, want the removed member", removed, err)
			}
			if want := [][3]uint64{{5, tt.memberId, tt.userId}}; !slices.Equal(f.access.deletedMembers, want) {
				t.Fatalf("deleted = %v, want %v", f.access.deletedMembers, want)
			}
		})
	}
}

func TestRemoveMember_ByOrganizationAdmin(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, ownerRoleId))
	f.access.accesses = map[uint64]domain.Access{5: {ProjectId: 5, Owner: true}}
	if _, err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: 4, ProjectId: 5, MemberId: 9}); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if want := [][3]uint64{{5, 9, 4}}; !slices.Equal(f.access.deletedMembers, want) {
		t.Fatalf("deleted = %v, want %v", f.access.deletedMembers, want)
	}
}

func TestRemoveMember_Rejected(t *testing.T) {
	tests := []struct {
		name        string
		memberships []membership
		userId      uint64
		memberId    uint64
		promoted    map[uint64][]uint64
		want        error
	}{
		{"not a member", []membership{member(3, ownerRoleId)}, 3, 9, nil, domain.ErrNotFound},
		{"editor removes an owner", []membership{member(3, ownerRoleId), member(9, ownerRoleId), member(4, editorRoleId)}, 4, 9, nil, domain.ErrForbidden},
		{"last owner leaving", []membership{member(3, ownerRoleId), member(9, editorRoleId)}, 3, 3, nil, domain.ErrLastOwner},
		{"last owner removed by another member", []membership{member(3, editorRoleId), member(9, ownerRoleId)}, 3, 9, nil, domain.ErrForbidden},
		{"editor removes a viewer being made owner", []membership{member(3, ownerRoleId), member(4, editorRoleId), member(9, viewerRoleId)}, 4, 9, map[uint64][]uint64{9: {ownerRoleId}}, domain.ErrMemberChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.memberships...)
			f.access.rolesAfterLock = tt.promoted
			_, err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: tt.userId, ProjectId: 5, MemberId: tt.memberId})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.deletedMembers) != 0 {
				t.Fatalf("deleted = %v, want none", f.access.deletedMembers)
			}
		})
	}
}

func TestRemoveMember_WithAnApiKey(t *testing.T) {
	tests := []struct {
		name     string
		memberId uint64
		want     error
	}{
		{"a viewer", 9, nil},
		{"another owner", 4, domain.ErrForbidden},
		{"its creator, an owner", 3, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(member(3, ownerRoleId), member(4, ownerRoleId), member(9, viewerRoleId))
			_, err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: 3, ProjectId: 5, MemberId: tt.memberId, ByApiKey: true})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLeaveProject(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, viewerRoleId))
	project, member, err := f.svc.Leave(context.Background(), domain.LeaveProjectCommand{UserId: 9, ProjectKey: "checkout"})
	if err != nil || project.Id != 5 || member.UserId != 9 {
		t.Fatalf("Leave = %+v, %+v, %v, want project 5 and member 9", project, member, err)
	}
	if want := [][3]uint64{{5, 9, 9}}; !slices.Equal(f.access.deletedMembers, want) {
		t.Fatalf("deleted = %v, want %v", f.access.deletedMembers, want)
	}
}

func TestLeaveProject_UnknownProject(t *testing.T) {
	f := newMemberFixture(member(3, ownerRoleId), member(9, viewerRoleId))
	_, _, err := f.svc.Leave(context.Background(), domain.LeaveProjectCommand{UserId: 9, ProjectKey: "billing"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want %v", err, domain.ErrNotFound)
	}
	if len(f.access.deletedMembers) != 0 {
		t.Fatalf("deleted = %v, want none", f.access.deletedMembers)
	}
}

package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakePermissions []domain.Permission

func (f fakePermissions) FindAll(_ context.Context) ([]domain.Permission, error) {
	return f, nil
}

type memberFixture struct {
	svc    *MemberDomainService
	access *fakeAccess
}

func newMemberFixture(assigned ...domain.UserSubjectRole) memberFixture {
	f := memberFixture{access: &fakeAccess{assigned: assigned}}
	roles := ownerRoles()
	roles[domain.EditorRole] = domain.Role{Id: 8, Name: domain.EditorRole}
	roles[domain.ViewerRole] = domain.Role{Id: 9, Name: domain.ViewerRole}
	permissions := fakePermissions{{Id: 1, Name: domain.ProjectRead}, {Id: 6, Name: domain.EnvironmentDelete}}
	environments := &fakeEnvironments{environments: map[uint64]domain.Environment{
		4:  {Id: 4, ProjectId: 5, Key: "production"},
		11: {Id: 11, ProjectId: 6, Key: "production"},
	}}
	f.svc = NewMemberDomainService(f.access, roles, permissions, environments)
	f.svc.now = func() time.Time { return now }
	return f
}

func projectRole(userId uint64, roleId uint64) domain.UserSubjectRole {
	return domain.UserSubjectRole{UserId: userId, RoleId: roleId, SubjectType: domain.PROJECT, SubjectId: 5}
}

func environmentRole(userId uint64, roleId uint64, environmentId uint64) domain.UserSubjectRole {
	return domain.UserSubjectRole{UserId: userId, RoleId: roleId, SubjectType: domain.ENVIRONMENT, SubjectId: environmentId}
}

func projectOverride(userId uint64, permissionId uint64, effect domain.Effect) domain.UserPermissionOverride {
	return domain.UserPermissionOverride{UserId: userId, PermissionId: permissionId, Effect: effect, SubjectType: domain.PROJECT, SubjectId: 5}
}

func environmentOverride(userId uint64, permissionId uint64, effect domain.Effect, environmentId uint64) domain.UserPermissionOverride {
	return domain.UserPermissionOverride{UserId: userId, PermissionId: permissionId, Effect: effect, SubjectType: domain.ENVIRONMENT, SubjectId: environmentId}
}

func TestUpdateMemberRole(t *testing.T) {
	tests := []struct {
		name       string
		assigned   []domain.UserSubjectRole
		role       string
		wantRoleId uint64
		wantLocked bool
	}{
		{"editor to owner", []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 8)}, domain.OwnerRole, 7, false},
		{"one of two owners to editor", []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 7)}, domain.EditorRole, 8, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			member, err := f.svc.UpdateRole(context.Background(), domain.UpdateMemberRoleCommand{UserId: 3, ProjectId: 5, MemberId: 9, Role: tt.role})
			if err != nil {
				t.Fatalf("UpdateRole: %v", err)
			}
			if member.UserId != 9 {
				t.Fatalf("member = %+v, want user 9", member)
			}
			stored, _ := f.access.FindRole(context.Background(), 9, domain.PROJECT, 5)
			if stored.RoleId != tt.wantRoleId || stored.UpdatedBy == nil || *stored.UpdatedBy != 3 {
				t.Fatalf("stored = %+v, want role %d updated by user 3", stored, tt.wantRoleId)
			}
			if f.access.locked != tt.wantLocked {
				t.Fatalf("locked owners = %v, want %v", f.access.locked, tt.wantLocked)
			}
		})
	}
}

func TestUpdateMemberRole_Rejected(t *testing.T) {
	tests := []struct {
		name     string
		assigned []domain.UserSubjectRole
		role     string
		want     error
	}{
		{"unknown role", []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 8)}, "ADMIN", domain.ErrInvalidInput},
		{"not a member", []domain.UserSubjectRole{projectRole(3, 7)}, domain.EditorRole, domain.ErrNotFound},
		{"last owner", []domain.UserSubjectRole{projectRole(3, 8), projectRole(9, 7)}, domain.EditorRole, domain.ErrLastOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			before := slices.Clone(f.access.assigned)
			_, err := f.svc.UpdateRole(context.Background(), domain.UpdateMemberRoleCommand{UserId: 3, ProjectId: 5, MemberId: 9, Role: tt.role})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !slices.Equal(f.access.assigned, before) {
				t.Fatalf("assigned = %+v, want it unchanged", f.access.assigned)
			}
		})
	}
}

func TestRemoveMember(t *testing.T) {
	tests := []struct {
		name     string
		assigned []domain.UserSubjectRole
		memberId uint64
	}{
		{"editor", []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 8)}, 9},
		{"owner leaving while another owner stays", []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 7)}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			if err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: 3, ProjectId: 5, MemberId: tt.memberId}); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if want := [][3]uint64{{5, tt.memberId, 3}}; !slices.Equal(f.access.deletedMembers, want) {
				t.Fatalf("deleted = %v, want %v", f.access.deletedMembers, want)
			}
		})
	}
}

func TestRemoveMember_Rejected(t *testing.T) {
	tests := []struct {
		name     string
		assigned []domain.UserSubjectRole
		want     error
	}{
		{"not a member", []domain.UserSubjectRole{projectRole(3, 7)}, domain.ErrNotFound},
		{"last owner", []domain.UserSubjectRole{projectRole(3, 8), projectRole(9, 7)}, domain.ErrLastOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			err := f.svc.Remove(context.Background(), domain.RemoveMemberCommand{UserId: 3, ProjectId: 5, MemberId: 9})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.deletedMembers) != 0 {
				t.Fatalf("deleted = %v, want none", f.access.deletedMembers)
			}
		})
	}
}

func TestAddMemberPermissions(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8))
	f.access.overrides = []domain.UserPermissionOverride{projectOverride(9, 1, domain.ALLOW)}

	command := domain.AddMemberPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, Overrides: []domain.PermissionOverride{
		{PermissionId: 1, Effect: domain.DENY},
		{PermissionId: 6, Effect: domain.ALLOW},
	}}
	member, err := f.svc.AddPermissions(context.Background(), command)
	if err != nil {
		t.Fatalf("AddPermissions: %v", err)
	}
	if member.UserId != 9 {
		t.Fatalf("member = %+v, want user 9", member)
	}
	if updated := f.access.overrides[0]; updated.Effect != domain.DENY || *updated.UpdatedBy != 3 {
		t.Fatalf("existing override = %+v, want DENY updated by user 3", updated)
	}
	want := projectOverride(9, 6, domain.ALLOW)
	want.Id, want.CreatedBy, want.CreatedAt = 2, 3, now
	if len(f.access.overrides) != 2 || f.access.overrides[1] != want {
		t.Fatalf("overrides = %+v, want the second to be %+v", f.access.overrides, want)
	}
}

func TestAddMemberPermissions_Rejected(t *testing.T) {
	tests := []struct {
		name      string
		assigned  []domain.UserSubjectRole
		overrides []domain.PermissionOverride
		want      error
	}{
		{"unknown permission", []domain.UserSubjectRole{projectRole(9, 8)}, []domain.PermissionOverride{{PermissionId: 1, Effect: domain.ALLOW}, {PermissionId: 2, Effect: domain.ALLOW}}, domain.ErrInvalidInput},
		{"repeated permission", []domain.UserSubjectRole{projectRole(9, 8)}, []domain.PermissionOverride{{PermissionId: 1, Effect: domain.ALLOW}, {PermissionId: 1, Effect: domain.DENY}}, domain.ErrInvalidInput},
		{"invalid effect", []domain.UserSubjectRole{projectRole(9, 8)}, []domain.PermissionOverride{{PermissionId: 1, Effect: "MAYBE"}}, domain.ErrInvalidInput},
		{"missing effect", []domain.UserSubjectRole{projectRole(9, 8)}, []domain.PermissionOverride{{PermissionId: 1}}, domain.ErrInvalidInput},
		{"not a member", []domain.UserSubjectRole{projectRole(3, 7)}, []domain.PermissionOverride{{PermissionId: 1, Effect: domain.ALLOW}}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			command := domain.AddMemberPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, Overrides: tt.overrides}
			if _, err := f.svc.AddPermissions(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.overrides) != 0 {
				t.Fatalf("overrides = %+v, want none", f.access.overrides)
			}
		})
	}
}

func TestRemoveMemberPermissions(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8))
	f.access.overrides = []domain.UserPermissionOverride{
		projectOverride(9, 1, domain.ALLOW),
		projectOverride(9, 6, domain.DENY),
		projectOverride(4, 1, domain.ALLOW),
	}

	command := domain.RemoveMemberPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, PermissionIds: []uint64{1, 2}}
	member, err := f.svc.RemovePermissions(context.Background(), command)
	if err != nil {
		t.Fatalf("RemovePermissions: %v", err)
	}
	if member.UserId != 9 {
		t.Fatalf("member = %+v, want user 9", member)
	}
	if removed := f.access.overrides[0]; !removed.IsDeleted || *removed.UpdatedBy != 3 {
		t.Fatalf("override = %+v, want it deleted by user 3", removed)
	}
	if f.access.overrides[1].IsDeleted || f.access.overrides[2].IsDeleted {
		t.Fatalf("overrides = %+v, want only the member's permission 1 deleted", f.access.overrides)
	}

	_, err = newMemberFixture(projectRole(3, 7)).svc.RemovePermissions(context.Background(), command)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemovePermissions for a non-member err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestSetMemberEnvironmentRole(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8))
	set := func(role string) domain.UserSubjectRole {
		t.Helper()
		command := domain.SetMemberEnvironmentRoleCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: 4, Role: role}
		member, err := f.svc.SetEnvironmentRole(context.Background(), command)
		if err != nil {
			t.Fatalf("SetEnvironmentRole %s: %v", role, err)
		}
		if member.UserId != 9 {
			t.Fatalf("member = %+v, want user 9", member)
		}
		stored, err := f.access.FindRole(context.Background(), 9, domain.ENVIRONMENT, 4)
		if err != nil {
			t.Fatalf("FindRole: %v", err)
		}
		return stored
	}

	viewer := set(domain.ViewerRole)
	if viewer.RoleId != 9 || viewer.CreatedBy != 3 || !viewer.CreatedAt.Equal(now) {
		t.Fatalf("stored = %+v, want the viewer role created by user 3", viewer)
	}
	editor := set(domain.EditorRole)
	if editor.Id != viewer.Id || editor.RoleId != 8 || editor.UpdatedBy == nil || *editor.UpdatedBy != 3 {
		t.Fatalf("stored = %+v, want row %d changed to the editor role by user 3", editor, viewer.Id)
	}
	if project, _ := f.access.FindRole(context.Background(), 9, domain.PROJECT, 5); project.RoleId != 8 {
		t.Fatalf("project role = %+v, want it untouched", project)
	}
}

func TestSetMemberEnvironmentRole_Rejected(t *testing.T) {
	tests := []struct {
		name          string
		assigned      []domain.UserSubjectRole
		environmentId uint64
		role          string
		want          error
	}{
		{"owner", []domain.UserSubjectRole{projectRole(9, 8)}, 4, domain.OwnerRole, domain.ErrInvalidInput},
		{"unknown role", []domain.UserSubjectRole{projectRole(9, 8)}, 4, "ADMIN", domain.ErrInvalidInput},
		{"not a member", []domain.UserSubjectRole{projectRole(3, 7)}, 4, domain.ViewerRole, domain.ErrNotFound},
		{"environment of another project", []domain.UserSubjectRole{projectRole(9, 8)}, 11, domain.ViewerRole, domain.ErrNotFound},
		{"unknown environment", []domain.UserSubjectRole{projectRole(9, 8)}, 99, domain.ViewerRole, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			before := slices.Clone(f.access.assigned)
			command := domain.SetMemberEnvironmentRoleCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: tt.environmentId, Role: tt.role}
			if _, err := f.svc.SetEnvironmentRole(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !slices.Equal(f.access.assigned, before) {
				t.Fatalf("assigned = %+v, want it unchanged", f.access.assigned)
			}
		})
	}
}

func TestRemoveMemberEnvironmentRole(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8), environmentRole(9, 9, 4), environmentRole(9, 9, 11))

	command := domain.RemoveMemberEnvironmentRoleCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: 4}
	member, err := f.svc.RemoveEnvironmentRole(context.Background(), command)
	if err != nil {
		t.Fatalf("RemoveEnvironmentRole: %v", err)
	}
	if member.UserId != 9 {
		t.Fatalf("member = %+v, want user 9", member)
	}
	want := []domain.UserSubjectRole{projectRole(3, 7), projectRole(9, 8), environmentRole(9, 9, 11)}
	if !slices.Equal(f.access.assigned, want) {
		t.Fatalf("assigned = %+v, want %+v", f.access.assigned, want)
	}

	command.EnvironmentId = 11
	if _, err := f.svc.RemoveEnvironmentRole(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemoveEnvironmentRole on another project's environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if !slices.Equal(f.access.assigned, want) {
		t.Fatalf("assigned = %+v, want another project's environment role untouched", f.access.assigned)
	}
}

func TestAddMemberEnvironmentPermissions(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8))

	command := domain.AddMemberEnvironmentPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: 4, Overrides: []domain.PermissionOverride{
		{PermissionId: 6, Effect: domain.ALLOW},
	}}
	member, err := f.svc.AddEnvironmentPermissions(context.Background(), command)
	if err != nil {
		t.Fatalf("AddEnvironmentPermissions: %v", err)
	}
	if member.UserId != 9 {
		t.Fatalf("member = %+v, want user 9", member)
	}
	want := environmentOverride(9, 6, domain.ALLOW, 4)
	want.Id, want.CreatedBy, want.CreatedAt = 1, 3, now
	if len(f.access.overrides) != 1 || f.access.overrides[0] != want {
		t.Fatalf("overrides = %+v, want [%+v]", f.access.overrides, want)
	}
}

func TestAddMemberEnvironmentPermissions_Rejected(t *testing.T) {
	tests := []struct {
		name          string
		assigned      []domain.UserSubjectRole
		environmentId uint64
		overrides     []domain.PermissionOverride
		want          error
	}{
		{"project permission", []domain.UserSubjectRole{projectRole(9, 8)}, 4, []domain.PermissionOverride{{PermissionId: 6, Effect: domain.ALLOW}, {PermissionId: 1, Effect: domain.DENY}}, domain.ErrInvalidInput},
		{"unknown permission", []domain.UserSubjectRole{projectRole(9, 8)}, 4, []domain.PermissionOverride{{PermissionId: 2, Effect: domain.ALLOW}}, domain.ErrInvalidInput},
		{"not a member", []domain.UserSubjectRole{projectRole(3, 7)}, 4, []domain.PermissionOverride{{PermissionId: 6, Effect: domain.ALLOW}}, domain.ErrNotFound},
		{"environment of another project", []domain.UserSubjectRole{projectRole(9, 8)}, 11, []domain.PermissionOverride{{PermissionId: 6, Effect: domain.ALLOW}}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMemberFixture(tt.assigned...)
			command := domain.AddMemberEnvironmentPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: tt.environmentId, Overrides: tt.overrides}
			if _, err := f.svc.AddEnvironmentPermissions(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.access.overrides) != 0 {
				t.Fatalf("overrides = %+v, want none", f.access.overrides)
			}
		})
	}
}

func TestRemoveMemberEnvironmentPermissions(t *testing.T) {
	f := newMemberFixture(projectRole(3, 7), projectRole(9, 8))
	f.access.overrides = []domain.UserPermissionOverride{
		environmentOverride(9, 6, domain.DENY, 4),
		projectOverride(9, 6, domain.DENY),
		environmentOverride(9, 6, domain.DENY, 11),
	}

	command := domain.RemoveMemberEnvironmentPermissionsCommand{UserId: 3, ProjectId: 5, MemberId: 9, EnvironmentId: 4, PermissionIds: []uint64{6}}
	member, err := f.svc.RemoveEnvironmentPermissions(context.Background(), command)
	if err != nil {
		t.Fatalf("RemoveEnvironmentPermissions: %v", err)
	}
	if member.UserId != 9 {
		t.Fatalf("member = %+v, want user 9", member)
	}
	if removed := f.access.overrides[0]; !removed.IsDeleted || *removed.UpdatedBy != 3 {
		t.Fatalf("override = %+v, want it deleted by user 3", removed)
	}
	if f.access.overrides[1].IsDeleted || f.access.overrides[2].IsDeleted {
		t.Fatalf("overrides = %+v, want only the environment 4 override deleted", f.access.overrides)
	}

	command.EnvironmentId = 11
	if _, err := f.svc.RemoveEnvironmentPermissions(context.Background(), command); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemoveEnvironmentPermissions on another project's environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if f.access.overrides[2].IsDeleted {
		t.Fatalf("override = %+v, want another project's environment override untouched", f.access.overrides[2])
	}
}

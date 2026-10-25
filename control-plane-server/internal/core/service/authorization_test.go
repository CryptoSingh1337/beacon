package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var (
	viewer = []string{domain.EnvironmentRead, domain.ProjectRead}
	editor = []string{domain.ProjectRead, domain.EnvironmentRead, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate}
	owner  = []string{domain.ProjectRead, domain.ProjectUpdate, domain.ProjectDelete, domain.EnvironmentRead, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.EnvironmentDelete, domain.MemberInvite, domain.MemberUpdate, domain.MemberRemove, domain.ApiKeyRead, domain.ApiKeyCreate, domain.ApiKeyRevoke, domain.FlagCreate, domain.FlagUpdate, domain.FlagDelete}
)

type fakeAccess struct {
	grants              []domain.Grant
	projectGrants       map[uint64][]domain.Grant
	projectGrantsArgs   [2]uint64
	findArgs            [3]uint64
	assigned            []domain.UserSubjectRole
	overrides           []domain.UserPermissionOverride
	locked              bool
	deletedMembers      [][3]uint64
	deletedProjects     []uint64
	deletedEnvironments []uint64
}

func (f *fakeAccess) FindGrants(_ context.Context, userId uint64, projectId uint64, environmentId uint64) ([]domain.Grant, error) {
	f.findArgs = [3]uint64{userId, projectId, environmentId}
	return f.grants, nil
}

func (f *fakeAccess) FindProjectGrants(_ context.Context, userId uint64, projectId uint64) (map[uint64][]domain.Grant, error) {
	f.projectGrantsArgs = [2]uint64{userId, projectId}
	return f.projectGrants, nil
}

func (f *fakeAccess) FindRole(_ context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64) (domain.UserSubjectRole, error) {
	for _, role := range f.assigned {
		if role.UserId == userId && role.SubjectType == subjectType && role.SubjectId == subjectId {
			return role, nil
		}
	}
	return domain.UserSubjectRole{}, domain.ErrNotFound
}

func (f *fakeAccess) AssignRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error) {
	if _, err := f.FindRole(ctx, role.UserId, role.SubjectType, role.SubjectId); err == nil {
		return domain.UserSubjectRole{}, domain.ErrAlreadyMember
	}
	role.Id = uint64(len(f.assigned) + 1)
	f.assigned = append(f.assigned, role)
	return role, nil
}

func (f *fakeAccess) UpdateRole(_ context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error) {
	for i, stored := range f.assigned {
		if stored.UserId == role.UserId && stored.SubjectType == role.SubjectType && stored.SubjectId == role.SubjectId {
			f.assigned[i].RoleId, f.assigned[i].UpdatedBy = role.RoleId, role.UpdatedBy
			return f.assigned[i], nil
		}
	}
	return domain.UserSubjectRole{}, domain.ErrNotFound
}

func (f *fakeAccess) SetRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error) {
	if _, err := f.FindRole(ctx, role.UserId, role.SubjectType, role.SubjectId); err == nil {
		role.UpdatedBy = &role.CreatedBy
		return f.UpdateRole(ctx, role)
	}
	return f.AssignRole(ctx, role)
}

func (f *fakeAccess) DeleteRole(_ context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64, _ uint64) error {
	f.assigned = slices.DeleteFunc(f.assigned, func(role domain.UserSubjectRole) bool {
		return role.UserId == userId && role.SubjectType == subjectType && role.SubjectId == subjectId
	})
	return nil
}

func (f *fakeAccess) LockProjectOwners(_ context.Context, projectId uint64) ([]domain.UserSubjectRole, error) {
	f.locked = true
	ownerId := ownerRoles()[domain.OwnerRole].Id
	var owners []domain.UserSubjectRole
	for _, role := range f.assigned {
		if role.SubjectType == domain.PROJECT && role.SubjectId == projectId && role.RoleId == ownerId {
			owners = append(owners, role)
		}
	}
	return owners, nil
}

func (f *fakeAccess) FindMembers(context.Context, uint64) ([]domain.Member, error) {
	return nil, nil
}

func (f *fakeAccess) FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error) {
	if _, err := f.FindRole(ctx, userId, domain.PROJECT, projectId); err != nil {
		return domain.Member{}, err
	}
	return domain.Member{UserId: userId}, nil
}

func (f *fakeAccess) SetOverride(_ context.Context, override domain.UserPermissionOverride) (domain.UserPermissionOverride, error) {
	for i, stored := range f.overrides {
		if !stored.IsDeleted && stored.UserId == override.UserId && stored.SubjectType == override.SubjectType &&
			stored.SubjectId == override.SubjectId && stored.PermissionId == override.PermissionId {
			f.overrides[i].Effect, f.overrides[i].UpdatedBy = override.Effect, &override.CreatedBy
			return f.overrides[i], nil
		}
	}
	override.Id = uint64(len(f.overrides) + 1)
	f.overrides = append(f.overrides, override)
	return override, nil
}

func (f *fakeAccess) DeleteOverrides(_ context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64, permissionIds []uint64, deletedBy uint64) error {
	for i, stored := range f.overrides {
		if stored.UserId == userId && stored.SubjectType == subjectType && stored.SubjectId == subjectId && slices.Contains(permissionIds, stored.PermissionId) {
			f.overrides[i].IsDeleted, f.overrides[i].UpdatedBy = true, &deletedBy
		}
	}
	return nil
}

func (f *fakeAccess) DeleteMemberAccess(_ context.Context, projectId uint64, userId uint64, deletedBy uint64) error {
	f.deletedMembers = append(f.deletedMembers, [3]uint64{projectId, userId, deletedBy})
	f.assigned = slices.DeleteFunc(f.assigned, func(role domain.UserSubjectRole) bool {
		return role.UserId == userId && role.SubjectType == domain.PROJECT && role.SubjectId == projectId
	})
	return nil
}

func (f *fakeAccess) DeleteProjectAccess(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

func (f *fakeAccess) DeleteEnvironmentAccess(_ context.Context, environmentId uint64, _ uint64) error {
	f.deletedEnvironments = append(f.deletedEnvironments, environmentId)
	return nil
}

func role(subject domain.SubjectType, permissions []string) []domain.Grant {
	if len(permissions) == 0 {
		return []domain.Grant{{SubjectType: subject, Effect: domain.ALLOW}}
	}
	grants := make([]domain.Grant, 0, len(permissions))
	for _, permission := range permissions {
		grants = append(grants, domain.Grant{SubjectType: subject, Permission: permission, Effect: domain.ALLOW})
	}
	return grants
}

func named(name string, grants []domain.Grant) []domain.Grant {
	for i := range grants {
		grants[i].Role = name
	}
	return grants
}

func override(subject domain.SubjectType, permission string, effect domain.Effect) []domain.Grant {
	return []domain.Grant{{SubjectType: subject, Permission: permission, Effect: effect, Override: true}}
}

func on(environmentId uint64, grants []domain.Grant) []domain.Grant {
	for i := range grants {
		grants[i].SubjectId = environmentId
	}
	return grants
}

func TestDecide(t *testing.T) {
	tests := []struct {
		name       string
		grants     []domain.Grant
		permission string
		want       error
	}{
		{"no grants", nil, domain.ProjectRead, domain.ErrNotFound},
		{"environment role without a project role", role(domain.ENVIRONMENT, owner), domain.FlagUpdate, domain.ErrNotFound},
		{"allow override without a project role", override(domain.PROJECT, domain.ProjectRead, domain.ALLOW), domain.ProjectRead, domain.ErrNotFound},
		{"viewer reads", role(domain.PROJECT, viewer), domain.ProjectRead, nil},
		{"viewer updates", role(domain.PROJECT, viewer), domain.ProjectUpdate, domain.ErrForbidden},
		{"role without permissions", role(domain.PROJECT, nil), domain.ProjectRead, domain.ErrForbidden},
		{"project owner in an environment without its own role", role(domain.PROJECT, owner), domain.FlagDelete, nil},
		{"editor who is a viewer in the environment", slices.Concat(role(domain.PROJECT, editor), role(domain.ENVIRONMENT, viewer)), domain.FlagUpdate, domain.ErrForbidden},
		{"viewer who is an owner in the environment", slices.Concat(role(domain.PROJECT, viewer), role(domain.ENVIRONMENT, owner)), domain.FlagDelete, nil},
		{"project deny beats an environment role", slices.Concat(role(domain.PROJECT, editor), role(domain.ENVIRONMENT, editor), override(domain.PROJECT, domain.FlagUpdate, domain.DENY)), domain.FlagUpdate, domain.ErrForbidden},
		{"environment deny beats the project role", slices.Concat(role(domain.PROJECT, editor), override(domain.ENVIRONMENT, domain.FlagUpdate, domain.DENY)), domain.FlagUpdate, domain.ErrForbidden},
		{"project owner ignores a deny", slices.Concat(named(domain.OwnerRole, role(domain.PROJECT, owner)), override(domain.PROJECT, domain.MemberUpdate, domain.DENY)), domain.MemberUpdate, nil},
		{"environment owner ignores a deny", slices.Concat(role(domain.PROJECT, viewer), named(domain.OwnerRole, role(domain.ENVIRONMENT, owner)), override(domain.PROJECT, domain.FlagDelete, domain.DENY)), domain.FlagDelete, nil},
		{"project owner who is an editor in the environment", slices.Concat(named(domain.OwnerRole, role(domain.PROJECT, owner)), role(domain.ENVIRONMENT, editor), override(domain.ENVIRONMENT, domain.FlagUpdate, domain.DENY)), domain.FlagUpdate, domain.ErrForbidden},
		{"owner still needs the permission", slices.Concat(named(domain.OwnerRole, role(domain.PROJECT, viewer)), override(domain.PROJECT, domain.ProjectUpdate, domain.DENY)), domain.ProjectUpdate, domain.ErrForbidden},
		{"deny beats allow", slices.Concat(role(domain.PROJECT, viewer), override(domain.PROJECT, domain.FlagUpdate, domain.ALLOW), override(domain.ENVIRONMENT, domain.FlagUpdate, domain.DENY)), domain.FlagUpdate, domain.ErrForbidden},
		{"environment role ignored for a project permission", slices.Concat(role(domain.PROJECT, viewer), named(domain.OwnerRole, role(domain.ENVIRONMENT, owner))), domain.MemberUpdate, domain.ErrForbidden},
		{"environment deny ignored for a project permission", slices.Concat(role(domain.PROJECT, editor), override(domain.ENVIRONMENT, domain.EnvironmentCreate, domain.DENY)), domain.EnvironmentCreate, nil},
		{"environment viewer ignored for renaming the environment", slices.Concat(role(domain.PROJECT, editor), role(domain.ENVIRONMENT, viewer)), domain.EnvironmentUpdate, nil},
		{"viewer reads an environment's flags", role(domain.PROJECT, viewer), domain.EnvironmentRead, nil},
		{"environment deny hides an environment's flags", slices.Concat(role(domain.PROJECT, viewer), override(domain.ENVIRONMENT, domain.EnvironmentRead, domain.DENY)), domain.EnvironmentRead, domain.ErrForbidden},
		{"allow grants what the role lacks", slices.Concat(role(domain.PROJECT, viewer), override(domain.ENVIRONMENT, domain.FlagUpdate, domain.ALLOW)), domain.FlagUpdate, nil},
		{"deny of another permission", slices.Concat(role(domain.PROJECT, owner), override(domain.PROJECT, domain.ProjectDelete, domain.DENY)), domain.ProjectRead, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decide(tt.grants, tt.permission)
			if !errors.Is(err, tt.want) {
				t.Fatalf("decide = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAuthorize(t *testing.T) {
	tests := []struct {
		name       string
		permission string
		want       error
	}{
		{"project permission is decided on the project", domain.EnvironmentCreate, nil},
		{"environment:update is decided on the project", domain.EnvironmentUpdate, nil},
		{"environment permission is decided in the environment", domain.FlagUpdate, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := &fakeAccess{grants: slices.Concat(role(domain.PROJECT, editor), on(3, role(domain.ENVIRONMENT, viewer)))}
			query := domain.AuthorizeQuery{UserId: 1, Permission: tt.permission, ProjectId: 2, EnvironmentId: 3}

			err := NewAuthorizationDomainService(access, fakePermissions{}).Authorize(context.Background(), query)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Authorize = %v, want %v", err, tt.want)
			}
			if access.findArgs != [3]uint64{1, 2, 3} {
				t.Fatalf("FindGrants args = %v, want user 1, project 2, environment 3", access.findArgs)
			}
		})
	}
}

func TestGetProjectAccess(t *testing.T) {
	tests := []struct {
		name    string
		grants  []domain.Grant
		want    domain.ProjectAccess
		wantErr error
	}{
		{"owner", named(domain.OwnerRole, role(domain.PROJECT, owner)), domain.ProjectAccess{ProjectId: 2, Role: domain.OwnerRole, Permissions: slices.Sorted(slices.Values(owner))}, nil},
		{"viewer", named(domain.ViewerRole, role(domain.PROJECT, viewer)), domain.ProjectAccess{ProjectId: 2, Role: domain.ViewerRole, Permissions: viewer}, nil},
		{"role without permissions", named(domain.ViewerRole, role(domain.PROJECT, nil)), domain.ProjectAccess{ProjectId: 2, Role: domain.ViewerRole, Permissions: []string{}}, nil},
		{"deny removes a permission", slices.Concat(named(domain.EditorRole, role(domain.PROJECT, editor)), override(domain.PROJECT, domain.EnvironmentCreate, domain.DENY)), domain.ProjectAccess{ProjectId: 2, Role: domain.EditorRole, Permissions: []string{domain.EnvironmentRead, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate, domain.ProjectRead}}, nil},
		{"deny leaves an owner's permissions", slices.Concat(named(domain.OwnerRole, role(domain.PROJECT, owner)), override(domain.PROJECT, domain.MemberUpdate, domain.DENY)), domain.ProjectAccess{ProjectId: 2, Role: domain.OwnerRole, Permissions: slices.Sorted(slices.Values(owner))}, nil},
		{"allow adds a permission", slices.Concat(named(domain.ViewerRole, role(domain.PROJECT, viewer)), override(domain.PROJECT, domain.MemberInvite, domain.ALLOW)), domain.ProjectAccess{ProjectId: 2, Role: domain.ViewerRole, Permissions: []string{domain.EnvironmentRead, domain.MemberInvite, domain.ProjectRead}}, nil},
		{
			"environment roles and overrides",
			slices.Concat(
				named(domain.EditorRole, role(domain.PROJECT, editor)),
				on(4, named(domain.ViewerRole, role(domain.ENVIRONMENT, viewer))),
				on(6, override(domain.ENVIRONMENT, domain.FlagDelete, domain.ALLOW)),
				on(6, override(domain.ENVIRONMENT, domain.ProjectUpdate, domain.ALLOW)),
			),
			domain.ProjectAccess{ProjectId: 2, Role: domain.EditorRole, Permissions: slices.Sorted(slices.Values(editor)), Environments: []domain.EnvironmentAccess{
				{EnvironmentId: 4, Role: domain.ViewerRole, Permissions: []string{domain.EnvironmentRead}},
				{EnvironmentId: 6, Role: domain.EditorRole, Permissions: []string{domain.EnvironmentRead, domain.FlagCreate, domain.FlagDelete, domain.FlagUpdate}},
			}},
			nil,
		},
		{"no grants", nil, domain.ProjectAccess{}, domain.ErrNotFound},
		{"allow override without a role", override(domain.PROJECT, domain.ProjectRead, domain.ALLOW), domain.ProjectAccess{}, domain.ErrNotFound},
		{"environment role without a project role", on(4, named(domain.EditorRole, role(domain.ENVIRONMENT, editor))), domain.ProjectAccess{}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := &fakeAccess{projectGrants: map[uint64][]domain.Grant{2: tt.grants, 7: named(domain.OwnerRole, role(domain.PROJECT, owner))}}
			query := domain.GetProjectAccessQuery{UserId: 1, ProjectId: 2}

			got, err := NewAuthorizationDomainService(access, fakePermissions{}).GetProjectAccess(context.Background(), query)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetProjectAccess error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("GetProjectAccess = %+v, want %+v", got, tt.want)
			}
			if access.projectGrantsArgs != [2]uint64{1, 2} {
				t.Fatalf("FindProjectGrants args = %v, want user 1, project 2", access.projectGrantsArgs)
			}
		})
	}
}

func TestListProjectAccess(t *testing.T) {
	access := &fakeAccess{projectGrants: map[uint64][]domain.Grant{
		7: slices.Concat(named(domain.ViewerRole, role(domain.PROJECT, viewer)), override(domain.PROJECT, domain.MemberInvite, domain.ALLOW)),
		3: named(domain.OwnerRole, role(domain.PROJECT, owner)),
		9: override(domain.PROJECT, domain.ProjectRead, domain.ALLOW),
	}}

	got, err := NewAuthorizationDomainService(access, fakePermissions{}).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err != nil {
		t.Fatalf("ListProjectAccess: %v", err)
	}
	want := []domain.ProjectAccess{
		{ProjectId: 3, Role: domain.OwnerRole, Permissions: slices.Sorted(slices.Values(owner))},
		{ProjectId: 7, Role: domain.ViewerRole, Permissions: []string{domain.EnvironmentRead, domain.MemberInvite, domain.ProjectRead}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProjectAccess = %+v, want %+v", got, want)
	}
	if access.projectGrantsArgs != [2]uint64{1, 0} {
		t.Fatalf("FindProjectGrants args = %v, want user 1, every project", access.projectGrantsArgs)
	}

	none, err := NewAuthorizationDomainService(&fakeAccess{}, fakePermissions{}).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err != nil || len(none) != 0 {
		t.Fatalf("ListProjectAccess without grants = %#v, %v, want an empty list", none, err)
	}
}

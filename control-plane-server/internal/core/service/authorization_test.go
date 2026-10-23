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
	viewer = []string{domain.ProjectRead}
	editor = []string{domain.ProjectRead, domain.EnvironmentCreate, domain.EnvironmentUpdate}
	owner  = []string{domain.ProjectRead, domain.ProjectUpdate, domain.ProjectDelete, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.EnvironmentDelete, domain.MemberInvite}
)

type fakeAccess struct {
	grants              []domain.Grant
	projectGrants       map[uint64][]domain.Grant
	projectGrantsUser   uint64
	findArgs            [3]uint64
	assigned            []domain.UserSubjectRole
	deletedProjects     []uint64
	deletedEnvironments []uint64
}

func (f *fakeAccess) FindGrants(_ context.Context, userId uint64, projectId uint64, environmentId uint64) ([]domain.Grant, error) {
	f.findArgs = [3]uint64{userId, projectId, environmentId}
	return f.grants, nil
}

func (f *fakeAccess) FindProjectGrants(_ context.Context, userId uint64) (map[uint64][]domain.Grant, error) {
	f.projectGrantsUser = userId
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

func TestDecide(t *testing.T) {
	tests := []struct {
		name       string
		grants     []domain.Grant
		permission string
		want       error
	}{
		{"no grants", nil, domain.ProjectRead, domain.ErrNotFound},
		{"environment role without a project role", role(domain.ENVIRONMENT, owner), domain.EnvironmentUpdate, domain.ErrNotFound},
		{"allow override without a project role", override(domain.PROJECT, domain.ProjectRead, domain.ALLOW), domain.ProjectRead, domain.ErrNotFound},
		{"viewer reads", role(domain.PROJECT, viewer), domain.ProjectRead, nil},
		{"viewer updates", role(domain.PROJECT, viewer), domain.ProjectUpdate, domain.ErrForbidden},
		{"role without permissions", role(domain.PROJECT, nil), domain.ProjectRead, domain.ErrForbidden},
		{"project owner in an environment without its own role", role(domain.PROJECT, owner), domain.EnvironmentDelete, nil},
		{"editor who is a viewer in the environment", slices.Concat(role(domain.PROJECT, editor), role(domain.ENVIRONMENT, viewer)), domain.EnvironmentUpdate, domain.ErrForbidden},
		{"viewer who is an owner in the environment", slices.Concat(role(domain.PROJECT, viewer), role(domain.ENVIRONMENT, owner)), domain.EnvironmentDelete, nil},
		{"project deny beats an environment role", slices.Concat(role(domain.PROJECT, owner), role(domain.ENVIRONMENT, owner), override(domain.PROJECT, domain.EnvironmentDelete, domain.DENY)), domain.EnvironmentDelete, domain.ErrForbidden},
		{"environment deny beats the project role", slices.Concat(role(domain.PROJECT, owner), override(domain.ENVIRONMENT, domain.EnvironmentUpdate, domain.DENY)), domain.EnvironmentUpdate, domain.ErrForbidden},
		{"deny beats allow", slices.Concat(role(domain.PROJECT, viewer), override(domain.PROJECT, domain.ProjectUpdate, domain.ALLOW), override(domain.ENVIRONMENT, domain.ProjectUpdate, domain.DENY)), domain.ProjectUpdate, domain.ErrForbidden},
		{"allow grants what the role lacks", slices.Concat(role(domain.PROJECT, viewer), override(domain.ENVIRONMENT, domain.EnvironmentUpdate, domain.ALLOW)), domain.EnvironmentUpdate, nil},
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
	project := domain.Project{Id: 2, Key: "checkout", Name: "Checkout"}
	tests := []struct {
		name       string
		key        string
		permission string
		want       domain.Project
		wantErr    error
		findArgs   [3]uint64
	}{
		{"allowed", project.Key, domain.ProjectRead, project, nil, [3]uint64{1, 2, 3}},
		{"denied", project.Key, domain.ProjectUpdate, domain.Project{}, domain.ErrForbidden, [3]uint64{1, 2, 3}},
		{"unknown key", "missing", domain.ProjectRead, domain.Project{}, domain.ErrNotFound, [3]uint64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &fakeProjects{projects: map[uint64]domain.Project{project.Id: project}}
			access := &fakeAccess{grants: role(domain.PROJECT, viewer)}
			query := domain.AuthorizeQuery{UserId: 1, Permission: tt.permission, ProjectKey: tt.key, EnvironmentId: 3}

			got, err := NewAuthorizationDomainService(projects, access).Authorize(context.Background(), query)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Fatalf("Authorize = %+v, %v, want %+v, %v", got, err, tt.want, tt.wantErr)
			}
			if access.findArgs != tt.findArgs {
				t.Fatalf("FindGrants args = %v, want %v", access.findArgs, tt.findArgs)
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
		{"deny removes a permission", slices.Concat(named(domain.EditorRole, role(domain.PROJECT, editor)), override(domain.PROJECT, domain.EnvironmentCreate, domain.DENY)), domain.ProjectAccess{ProjectId: 2, Role: domain.EditorRole, Permissions: []string{domain.EnvironmentUpdate, domain.ProjectRead}}, nil},
		{"allow adds a permission", slices.Concat(named(domain.ViewerRole, role(domain.PROJECT, viewer)), override(domain.PROJECT, domain.MemberInvite, domain.ALLOW)), domain.ProjectAccess{ProjectId: 2, Role: domain.ViewerRole, Permissions: []string{domain.MemberInvite, domain.ProjectRead}}, nil},
		{"no grants", nil, domain.ProjectAccess{}, domain.ErrNotFound},
		{"allow override without a role", override(domain.PROJECT, domain.ProjectRead, domain.ALLOW), domain.ProjectAccess{}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := &fakeAccess{grants: tt.grants}
			query := domain.GetProjectAccessQuery{UserId: 1, ProjectId: 2}

			got, err := NewAuthorizationDomainService(&fakeProjects{}, access).GetProjectAccess(context.Background(), query)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetProjectAccess error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("GetProjectAccess = %+v, want %+v", got, tt.want)
			}
			if access.findArgs != [3]uint64{1, 2, 0} {
				t.Fatalf("FindGrants args = %v, want user 1, project 2, no environment", access.findArgs)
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

	got, err := NewAuthorizationDomainService(&fakeProjects{}, access).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err != nil {
		t.Fatalf("ListProjectAccess: %v", err)
	}
	want := []domain.ProjectAccess{
		{ProjectId: 3, Role: domain.OwnerRole, Permissions: slices.Sorted(slices.Values(owner))},
		{ProjectId: 7, Role: domain.ViewerRole, Permissions: []string{domain.MemberInvite, domain.ProjectRead}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListProjectAccess = %+v, want %+v", got, want)
	}
	if access.projectGrantsUser != 1 {
		t.Fatalf("FindProjectGrants user = %d, want 1", access.projectGrantsUser)
	}

	none, err := NewAuthorizationDomainService(&fakeProjects{}, &fakeAccess{}).ListProjectAccess(context.Background(), domain.ListProjectAccessQuery{UserId: 1})
	if err != nil || len(none) != 0 {
		t.Fatalf("ListProjectAccess without grants = %#v, %v, want an empty list", none, err)
	}
}

package service

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeProjects struct {
	projects map[uint64]domain.Project
	nextId   uint64
}

func (f *fakeProjects) Create(_ context.Context, project domain.Project) (domain.Project, error) {
	f.nextId++
	project.Id = f.nextId
	f.projects[project.Id] = project
	return project, nil
}

func (f *fakeProjects) FindById(_ context.Context, id uint64) (domain.Project, error) {
	project, ok := f.projects[id]
	if !ok || project.IsDeleted {
		return domain.Project{}, domain.ErrNotFound
	}
	return project, nil
}

func (f *fakeProjects) FindByKey(_ context.Context, key string) (domain.Project, error) {
	for _, project := range f.projects {
		if project.Key == key && !project.IsDeleted {
			return project, nil
		}
	}
	return domain.Project{}, domain.ErrNotFound
}

func (f *fakeProjects) FindByMember(_ context.Context, _ uint64) ([]domain.Project, error) {
	return nil, nil
}

func (f *fakeProjects) Update(ctx context.Context, project domain.Project) (domain.Project, error) {
	stored, err := f.FindById(ctx, project.Id)
	if err != nil {
		return domain.Project{}, err
	}
	stored.Name, stored.Description, stored.UpdatedBy = project.Name, project.Description, project.UpdatedBy
	f.projects[project.Id] = stored
	return stored, nil
}

func (f *fakeProjects) Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Project, error) {
	stored, err := f.FindById(ctx, id)
	if err != nil {
		return domain.Project{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.projects[id] = stored
	return stored, nil
}

type fakeRoles map[string]domain.Role

func (f fakeRoles) FindByName(_ context.Context, name string) (domain.Role, error) {
	role, ok := f[name]
	if !ok {
		return domain.Role{}, domain.ErrNotFound
	}
	return role, nil
}

type projectFixture struct {
	svc          *ProjectDomainService
	projects     *fakeProjects
	environments *fakeEnvironments
	flags        *fakeFlags
	access       *fakeAccess
	invitations  *fakeInvitations
	apiKeys      *fakeApiKeys
}

func newProjectFixture(roles fakeRoles) projectFixture {
	f := projectFixture{
		projects:     &fakeProjects{projects: map[uint64]domain.Project{}},
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{}},
		flags:        &fakeFlags{flags: map[uint64]domain.Flag{}},
		access:       &fakeAccess{},
		invitations:  &fakeInvitations{invitations: map[uint64]domain.Invitation{}},
		apiKeys:      &fakeApiKeys{apiKeys: map[uint64]domain.ApiKey{}},
	}
	f.svc = NewProjectDomainService(f.projects, f.environments, f.flags, roles, f.access, f.invitations, f.apiKeys)
	f.svc.now = func() time.Time { return now }
	return f
}

func ownerRoles() fakeRoles {
	return fakeRoles{domain.OwnerRole: {Id: 7, Name: domain.OwnerRole}}
}

func TestCreateProject(t *testing.T) {
	f := newProjectFixture(ownerRoles())
	project, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "  Checkout ", Description: new("Payments")})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if project.Id == 0 || project.Name != "Checkout" || *project.Description != "Payments" || project.CreatedBy != 3 || !project.CreatedAt.Equal(now) {
		t.Fatalf("project = %+v, want the trimmed name created by user 3", project)
	}
	if key, err := base64.RawURLEncoding.DecodeString(project.Key); err != nil || len(key) != 16 {
		t.Fatalf("key = %q, want a 16-byte UUID as unpadded base64url", project.Key)
	}
	want := domain.UserSubjectRole{Id: 1, UserId: 3, RoleId: 7, SubjectId: project.Id, SubjectType: domain.PROJECT, CreatedBy: 3, CreatedAt: now}
	if len(f.access.assigned) != 1 || f.access.assigned[0] != want {
		t.Fatalf("assigned = %+v, want %+v", f.access.assigned, want)
	}

	other, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Billing"})
	if err != nil || other.Key == project.Key {
		t.Fatalf("second Create = %+v, %v, want a different key than %q", other, err, project.Key)
	}
}

func TestCreateProject_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		roles fakeRoles
		input string
		want  error
	}{
		{"blank name", ownerRoles(), "  ", domain.ErrInvalidInput},
		{"long name", ownerRoles(), strings.Repeat("x", 256), domain.ErrInvalidInput},
		{"no owner role", fakeRoles{}, "Checkout", domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newProjectFixture(tt.roles)
			_, err := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: tt.input})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.projects.projects) != 0 || len(f.access.assigned) != 0 {
				t.Fatalf("created %d projects and %d roles, want none", len(f.projects.projects), len(f.access.assigned))
			}
		})
	}
}

func TestValidateName_CountsCharacters(t *testing.T) {
	if name, err := validateName(strings.Repeat("é", 255)); err != nil || name != strings.Repeat("é", 255) {
		t.Fatalf("255 two-byte characters = %v, want accepted", err)
	}
	if _, err := validateName(strings.Repeat("é", 256)); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("256 characters = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestUpdateProject(t *testing.T) {
	f := newProjectFixture(ownerRoles())
	created, _ := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})

	updated, err := f.svc.Update(context.Background(), domain.UpdateProjectCommand{UserId: 4, ProjectId: created.Id, Name: " Billing "})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Billing" || updated.Description != nil || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the trimmed name updated by user 4", updated)
	}
}

func TestDeleteProject(t *testing.T) {
	f := newProjectFixture(ownerRoles())
	project, _ := f.svc.Create(context.Background(), domain.CreateProjectCommand{UserId: 3, Name: "Checkout"})
	f.environments.environments[1] = domain.Environment{Id: 1, ProjectId: project.Id}

	if err := f.svc.Delete(context.Background(), domain.DeleteProjectCommand{UserId: 3, ProjectId: project.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !f.projects.projects[project.Id].IsDeleted || !f.environments.environments[1].IsDeleted {
		t.Fatalf("project = %+v, environment = %+v, want both deleted", f.projects.projects[project.Id], f.environments.environments[1])
	}
	if len(f.access.deletedProjects) != 1 || f.access.deletedProjects[0] != project.Id {
		t.Fatalf("deleted access of projects %v, want [%d]", f.access.deletedProjects, project.Id)
	}
	if len(f.invitations.deletedProjects) != 1 || f.invitations.deletedProjects[0] != project.Id {
		t.Fatalf("deleted invitations of projects %v, want [%d]", f.invitations.deletedProjects, project.Id)
	}
	if len(f.apiKeys.deletedProjects) != 1 || f.apiKeys.deletedProjects[0] != project.Id {
		t.Fatalf("deleted API keys of projects %v, want [%d]", f.apiKeys.deletedProjects, project.Id)
	}
	if len(f.flags.deletedProjects) != 1 || f.flags.deletedProjects[0] != project.Id {
		t.Fatalf("deleted flags of projects %v, want [%d]", f.flags.deletedProjects, project.Id)
	}

	err := f.svc.Delete(context.Background(), domain.DeleteProjectCommand{UserId: 3, ProjectId: project.Id})
	if !errors.Is(err, domain.ErrNotFound) || len(f.access.deletedProjects) != 1 {
		t.Fatalf("second Delete = %v with %d access deletes, want %v and no new delete", err, len(f.access.deletedProjects), domain.ErrNotFound)
	}
}

package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeEnvironments struct {
	environments map[uint64]domain.Environment
	nextId       uint64
}

func (f *fakeEnvironments) Create(_ context.Context, environment domain.Environment) (domain.Environment, error) {
	for _, stored := range f.environments {
		if !stored.IsDeleted && stored.ProjectId == environment.ProjectId && stored.Key == environment.Key {
			return domain.Environment{}, domain.ErrEnvironmentKeyTaken
		}
	}
	f.nextId++
	environment.Id = f.nextId
	f.environments[environment.Id] = environment
	return environment, nil
}

func (f *fakeEnvironments) FindByProject(_ context.Context, _ uint64) ([]domain.Environment, error) {
	return nil, nil
}

func (f *fakeEnvironments) FindById(_ context.Context, projectId uint64, id uint64) (domain.Environment, error) {
	return f.find(projectId, id)
}

func (f *fakeEnvironments) find(projectId uint64, id uint64) (domain.Environment, error) {
	stored, ok := f.environments[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.Environment{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeEnvironments) Update(_ context.Context, environment domain.Environment) (domain.Environment, error) {
	stored, err := f.find(environment.ProjectId, environment.Id)
	if err != nil {
		return domain.Environment{}, err
	}
	stored.Name, stored.Description, stored.UpdatedBy = environment.Name, environment.Description, environment.UpdatedBy
	f.environments[stored.Id] = stored
	return stored, nil
}

func (f *fakeEnvironments) Delete(_ context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Environment, error) {
	stored, err := f.find(projectId, id)
	if err != nil {
		return domain.Environment{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.environments[id] = stored
	return stored, nil
}

func (f *fakeEnvironments) DeleteByProject(_ context.Context, projectId uint64, deletedBy uint64) error {
	for id, stored := range f.environments {
		if stored.ProjectId == projectId && !stored.IsDeleted {
			stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
			f.environments[id] = stored
		}
	}
	return nil
}

type environmentFixture struct {
	svc          *EnvironmentDomainService
	environments *fakeEnvironments
	access       *fakeAccess
}

func newEnvironmentFixture() environmentFixture {
	f := environmentFixture{
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{}},
		access:       &fakeAccess{},
	}
	f.svc = NewEnvironmentDomainService(f.environments, f.access)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		wantKey string
	}{
		{"Production", "production"},
		{"  Staging   EU ", "staging_eu"},
		{"qa-1_blue", "qa-1_blue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newEnvironmentFixture()
			environment, err := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: tt.name})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if environment.Key != tt.wantKey || environment.Name != strings.TrimSpace(tt.name) || environment.ProjectId != 2 || environment.CreatedBy != 3 {
				t.Fatalf("environment = %+v, want key %q in project 2 created by user 3", environment, tt.wantKey)
			}
		})
	}
}

func TestCreateEnvironment_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"blank name", " "},
		{"punctuation", "Prod!"},
		{"non-ASCII letter", "Prodé"},
		{"key too long", strings.Repeat("x", 65)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newEnvironmentFixture()
			_, err := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: tt.input})
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if len(f.environments.environments) != 0 {
				t.Fatalf("created %d environments, want 0", len(f.environments.environments))
			}
		})
	}
}

func TestCreateEnvironment_KeyTaken(t *testing.T) {
	f := newEnvironmentFixture()
	if _, err := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Staging EU"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	_, err := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "staging  eu"})
	if !errors.Is(err, domain.ErrEnvironmentKeyTaken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrEnvironmentKeyTaken)
	}
}

func TestGetEnvironment(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})

	found, err := f.svc.Get(context.Background(), domain.GetEnvironmentQuery{ProjectId: 2, EnvironmentId: created.Id})
	if err != nil || found.Id != created.Id {
		t.Fatalf("Get = %+v, %v, want environment %d", found, err, created.Id)
	}

	_, err = f.svc.Get(context.Background(), domain.GetEnvironmentQuery{ProjectId: 9, EnvironmentId: created.Id})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get in another project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestUpdateEnvironment(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})

	updated, err := f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 2, EnvironmentId: created.Id, Name: "Live"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Live" || updated.Key != "production" || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the new name and the original key", updated)
	}

	_, err = f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 9, EnvironmentId: created.Id, Name: "Live"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update in another project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteEnvironment(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})

	if err := f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !f.environments.environments[created.Id].IsDeleted {
		t.Fatalf("environment = %+v, want deleted", f.environments.environments[created.Id])
	}
	if len(f.access.deletedEnvironments) != 1 || f.access.deletedEnvironments[0] != created.Id {
		t.Fatalf("deleted access of environments %v, want [%d]", f.access.deletedEnvironments, created.Id)
	}

	err := f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id})
	if !errors.Is(err, domain.ErrNotFound) || len(f.access.deletedEnvironments) != 1 {
		t.Fatalf("second Delete = %v, want %v and no new access delete", err, domain.ErrNotFound)
	}
}

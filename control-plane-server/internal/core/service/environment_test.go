package service

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeEnvironments struct {
	environments map[uint64]domain.Environment
	nextId       uint64
	updateErr    error
	locked       []uint64
}

func (f *fakeEnvironments) Create(_ context.Context, environment domain.Environment) (domain.Environment, error) {
	for _, stored := range f.environments {
		if !stored.IsDeleted && stored.ProjectId == environment.ProjectId && stored.Key == environment.Key {
			return domain.Environment{}, domain.ErrEnvironmentKeyTaken
		}
	}
	f.nextId++
	environment.Id, environment.Version = f.nextId, 1
	f.environments[environment.Id] = environment
	return environment, nil
}

func (f *fakeEnvironments) FindByProject(_ context.Context, projectId uint64) ([]domain.Environment, error) {
	var environments []domain.Environment
	for _, id := range slices.Sorted(maps.Keys(f.environments)) {
		if stored := f.environments[id]; !stored.IsDeleted && stored.ProjectId == projectId {
			environments = append(environments, stored)
		}
	}
	return environments, nil
}

func (f *fakeEnvironments) FindPageByProject(ctx context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.Environment], error) {
	environments, err := f.FindByProject(ctx, projectId)
	return domain.Page[domain.Environment]{Items: environments}, err
}

func (f *fakeEnvironments) FindById(_ context.Context, projectId uint64, id uint64) (domain.Environment, error) {
	stored, ok := f.environments[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.Environment{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeEnvironments) LockById(ctx context.Context, projectId uint64, id uint64) (domain.Environment, error) {
	f.locked = append(f.locked, id)
	return f.FindById(ctx, projectId, id)
}

func (f *fakeEnvironments) Update(ctx context.Context, environment domain.Environment) (domain.Environment, error) {
	if f.updateErr != nil {
		return domain.Environment{}, f.updateErr
	}
	stored, err := f.FindById(ctx, environment.ProjectId, environment.Id)
	if err != nil || stored.Version != environment.Version {
		return domain.Environment{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.UpdatedBy = environment.Name, environment.Description, environment.UpdatedBy
	stored.Version++
	f.environments[stored.Id] = stored
	return stored, nil
}

func (f *fakeEnvironments) SetProtected(ctx context.Context, projectId uint64, id uint64, protected bool, updatedBy uint64) (domain.Environment, error) {
	stored, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return domain.Environment{}, err
	}
	stored.Protected, stored.UpdatedBy = protected, &updatedBy
	f.environments[id] = stored
	return stored, nil
}

func (f *fakeEnvironments) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Environment, error) {
	stored, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return domain.Environment{}, err
	}
	if stored.Protected {
		return domain.Environment{}, domain.ErrNotFound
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
	svc            *EnvironmentDomainService
	environments   *fakeEnvironments
	flags          *fakeFlags
	changeRequests *fakeChangeRequests
}

func newEnvironmentFixture() environmentFixture {
	f := environmentFixture{
		environments:   &fakeEnvironments{environments: map[uint64]domain.Environment{}},
		flags:          &fakeFlags{flags: map[uint64]domain.Flag{}},
		changeRequests: &fakeChangeRequests{requests: map[uint64]domain.ChangeRequest{}},
	}
	f.svc = NewEnvironmentDomainService(f.environments, f.flags, f.changeRequests)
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

func TestUpdateEnvironment(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})

	updated, err := f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 2, EnvironmentId: created.Id, Version: 1, Name: "Live"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Live" || updated.Key != "production" || updated.Version != 2 || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the new name and the original key at version 2", updated)
	}

	_, err = f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 2, EnvironmentId: created.Id, Version: 1, Name: "Stale"})
	if !errors.Is(err, domain.ErrEnvironmentChanged) || f.environments.environments[created.Id].Name != "Live" {
		t.Fatalf("Update at a stale version err = %v, want %v and the name kept", err, domain.ErrEnvironmentChanged)
	}

	_, err = f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 9, EnvironmentId: created.Id, Version: 2, Name: "Live"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	f.environments.updateErr = domain.ErrNotFound
	_, err = f.svc.Update(context.Background(), domain.UpdateEnvironmentCommand{UserId: 4, ProjectId: 2, EnvironmentId: created.Id, Version: 2, Name: "Concurrent"})
	if !errors.Is(err, domain.ErrEnvironmentChanged) {
		t.Fatalf("concurrent Update err = %v, want %v", err, domain.ErrEnvironmentChanged)
	}
}

func TestDeleteEnvironment(t *testing.T) {
	f := newEnvironmentFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateEnvironmentCommand{UserId: 3, ProjectId: 2, Name: "Production"})

	deleted, err := f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id})
	if err != nil || deleted.Id != created.Id || deleted.Name != "Production" {
		t.Fatalf("Delete = %+v, %v, want the deleted environment", deleted, err)
	}
	if !f.environments.environments[created.Id].IsDeleted {
		t.Fatalf("environment = %+v, want deleted", f.environments.environments[created.Id])
	}
	if len(f.flags.deletedEnvironments) != 1 || f.flags.deletedEnvironments[0] != created.Id {
		t.Fatalf("deleted flags of environments %v, want [%d]", f.flags.deletedEnvironments, created.Id)
	}

	_, err = f.svc.Delete(context.Background(), domain.DeleteEnvironmentCommand{UserId: 3, ProjectId: 2, EnvironmentId: created.Id})
	if !errors.Is(err, domain.ErrNotFound) || len(f.flags.deletedEnvironments) != 1 {
		t.Fatalf("second Delete = %v, want %v and no new flag delete", err, domain.ErrNotFound)
	}
}

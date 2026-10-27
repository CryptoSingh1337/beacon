package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeFlags struct {
	flags               map[uint64]domain.Flag
	nextId              uint64
	updateErr           error
	deletedEnvironments []uint64
	deletedProjects     []uint64
}

func (f *fakeFlags) Create(_ context.Context, flag domain.Flag) (domain.Flag, error) {
	for _, stored := range f.flags {
		if !stored.IsDeleted && stored.EnvironmentId == flag.EnvironmentId && stored.Key == flag.Key {
			return domain.Flag{}, domain.ErrFlagKeyTaken
		}
	}
	f.nextId++
	flag.Id = f.nextId
	f.flags[flag.Id] = flag
	return flag, nil
}

func (f *fakeFlags) FindByEnvironment(context.Context, uint64, domain.PageRequest) (domain.Page[domain.Flag], error) {
	return domain.Page[domain.Flag]{}, nil
}

func (f *fakeFlags) FindById(_ context.Context, environmentId uint64, id uint64) (domain.Flag, error) {
	stored, ok := f.flags[id]
	if !ok || stored.IsDeleted || stored.EnvironmentId != environmentId {
		return domain.Flag{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeFlags) Update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	if f.updateErr != nil {
		return domain.Flag{}, f.updateErr
	}
	stored, err := f.FindById(ctx, flag.EnvironmentId, flag.Id)
	if err != nil || stored.Version != flag.Version {
		return domain.Flag{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.Expression = flag.Name, flag.Description, flag.Expression
	stored.Value, stored.StartsAt, stored.EndsAt, stored.UpdatedBy = flag.Value, flag.StartsAt, flag.EndsAt, flag.UpdatedBy
	stored.Version++
	f.flags[stored.Id] = stored
	return stored, nil
}

func (f *fakeFlags) Toggle(ctx context.Context, environmentId uint64, id uint64, enabled bool, updatedBy uint64) (domain.Flag, error) {
	stored, err := f.FindById(ctx, environmentId, id)
	if err != nil {
		return domain.Flag{}, err
	}
	stored.Enabled, stored.UpdatedBy = enabled, &updatedBy
	f.flags[id] = stored
	return stored, nil
}

func (f *fakeFlags) Delete(ctx context.Context, environmentId uint64, id uint64, deletedBy uint64) (domain.Flag, error) {
	stored, err := f.FindById(ctx, environmentId, id)
	if err != nil {
		return domain.Flag{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.flags[id] = stored
	return stored, nil
}

func (f *fakeFlags) DeleteByEnvironment(_ context.Context, environmentId uint64, _ uint64) error {
	f.deletedEnvironments = append(f.deletedEnvironments, environmentId)
	return nil
}

func (f *fakeFlags) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type fakeEngine struct {
	validated []string
}

func (f *fakeEngine) Evaluate(_ context.Context, _ string, _ map[string]any) (bool, error) {
	return false, nil
}

func (f *fakeEngine) Validate(_ context.Context, rule string) error {
	f.validated = append(f.validated, rule)
	if strings.HasSuffix(rule, ">") {
		return domain.ErrInvalidRule
	}
	return nil
}

type flagFixture struct {
	svc    *FlagDomainService
	flags  *fakeFlags
	engine *fakeEngine
}

func newFlagFixture() flagFixture {
	f := flagFixture{flags: &fakeFlags{flags: map[uint64]domain.Flag{}}, engine: &fakeEngine{}}
	f.svc = NewFlagDomainService(f.flags, f.engine)
	f.svc.now = func() time.Time { return now }
	return f
}

func createFlagCommand(key string, flagType domain.FlagType, value string) domain.CreateFlagCommand {
	return domain.CreateFlagCommand{UserId: 3, EnvironmentId: 4, Key: key, Name: "Dark mode", Type: flagType, Value: value}
}

func TestCreateFlag(t *testing.T) {
	tests := []struct {
		name      string
		flagType  domain.FlagType
		value     string
		wantValue string
	}{
		{"boolean", domain.BOOLEAN, "true", "true"},
		{"string", domain.STRING, `"blue"`, `"blue"`},
		{"number", domain.NUMBER, " 4.5 ", "4.5"},
		{"json object", domain.JSON, `{ "colors": ["red", "blue"] }`, `{"colors":["red","blue"]}`},
		{"json array", domain.JSON, `[1, 2]`, `[1,2]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			flag, err := f.svc.Create(context.Background(), createFlagCommand("dark-mode_1", tt.flagType, tt.value))
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if flag.Key != "dark-mode_1" || flag.Type != tt.flagType || flag.Value != tt.wantValue || flag.EnvironmentId != 4 || flag.CreatedBy != 3 {
				t.Fatalf("flag = %+v, want key dark-mode_1 in environment 4 with value %s", flag, tt.wantValue)
			}
			if flag.Version != 1 || !flag.StartsAt.Equal(now) || flag.Expression != nil || len(f.engine.validated) != 0 {
				t.Fatalf("flag = %+v, validated = %v, want version 1 starting now with no expression", flag, f.engine.validated)
			}
		})
	}
}

func TestCreateFlag_ExpressionAndSchedule(t *testing.T) {
	f := newFlagFixture()
	startsAt, endsAt := now.Add(time.Hour), now.Add(2*time.Hour)
	command := createFlagCommand("checkout", domain.BOOLEAN, "true")
	command.Name, command.Expression, command.StartsAt, command.EndsAt = "  Checkout ", new(`  Rider.age > 20 `), &startsAt, &endsAt

	flag, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if flag.Name != "Checkout" || *flag.Expression != "Rider.age > 20" || !flag.StartsAt.Equal(startsAt) || !flag.EndsAt.Equal(endsAt) {
		t.Fatalf("flag = %+v, want the trimmed name and expression and the given schedule", flag)
	}
	if len(f.engine.validated) != 1 || f.engine.validated[0] != "Rider.age > 20" {
		t.Fatalf("validated = %v, want the trimmed expression", f.engine.validated)
	}

	command.Key, command.Expression = "blank", new("  ")
	if flag, err := f.svc.Create(context.Background(), command); err != nil || flag.Expression != nil {
		t.Fatalf("Create with a blank expression = %+v, %v, want no expression", flag, err)
	}
}

func TestCreateFlag_Invalid(t *testing.T) {
	before := now.Add(-time.Hour)
	tests := []struct {
		name    string
		command domain.CreateFlagCommand
		want    error
	}{
		{"key with a space", createFlagCommand("dark mode", domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"key with uppercase", createFlagCommand("DarkMode", domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"key too long", createFlagCommand(strings.Repeat("x", 65), domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"unknown type", createFlagCommand("dark", "DATE", `"2026-10-25"`), domain.ErrInvalidInput},
		{"value not JSON", createFlagCommand("dark", domain.STRING, "blue"), domain.ErrInvalidInput},
		{"null value", createFlagCommand("dark", domain.BOOLEAN, "null"), domain.ErrInvalidInput},
		{"boolean as a string", createFlagCommand("dark", domain.BOOLEAN, `"true"`), domain.ErrInvalidInput},
		{"number as a string", createFlagCommand("dark", domain.NUMBER, `"4"`), domain.ErrInvalidInput},
		{"string as a number", createFlagCommand("dark", domain.STRING, "4"), domain.ErrInvalidInput},
		{"json as a string", createFlagCommand("dark", domain.JSON, `"{}"`), domain.ErrInvalidInput},
		{"blank name", domain.CreateFlagCommand{Key: "dark", Name: " ", Type: domain.BOOLEAN, Value: "true"}, domain.ErrInvalidInput},
		{"malformed expression", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Value: "true", Expression: new("Rider.age >")}, domain.ErrInvalidRule},
		{"ends before it starts", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Value: "true", EndsAt: &before}, domain.ErrInvalidInput},
		{"ends when it starts", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Value: "true", EndsAt: &now}, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			_, err := f.svc.Create(context.Background(), tt.command)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.flags.flags) != 0 {
				t.Fatalf("created %d flags, want 0", len(f.flags.flags))
			}
		})
	}
}

func TestCreateFlag_KeyTaken(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	if _, err := f.svc.Create(context.Background(), createFlagCommand("dark", domain.STRING, `"on"`)); !errors.Is(err, domain.ErrFlagKeyTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrFlagKeyTaken)
	}
	other := createFlagCommand("dark", domain.BOOLEAN, "true")
	other.EnvironmentId = 5
	if _, err := f.svc.Create(context.Background(), other); err != nil {
		t.Fatalf("Create in another environment: %v", err)
	}
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "false")); err != nil {
		t.Fatalf("Create after deleting the key's flag: %v", err)
	}
}

func updateFlagCommand(flagId uint64, version uint64, value string) domain.UpdateFlagCommand {
	return domain.UpdateFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: flagId, Version: version, Name: "Night mode", Value: value, StartsAt: now}
}

func TestUpdateFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.JSON, `{"a": 1}`))

	command := updateFlagCommand(created.Id, 1, `[ 1 ]`)
	command.Expression = new("Rider.age > 20")
	updated, err := f.svc.Update(context.Background(), command)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Night mode" || updated.Value != "[1]" || *updated.Expression != "Rider.age > 20" || *updated.UpdatedBy != 6 {
		t.Fatalf("updated = %+v, want the new fields", updated)
	}
	if updated.Key != "dark" || updated.Type != domain.JSON || updated.Version != 2 {
		t.Fatalf("updated = %+v, want the original key and type at version 2", updated)
	}
}

func TestUpdateFlag_Rejected(t *testing.T) {
	before := now.Add(-time.Hour)
	tests := []struct {
		name      string
		command   func(flagId uint64) domain.UpdateFlagCommand
		updateErr error
		want      error
	}{
		{"stale version", func(id uint64) domain.UpdateFlagCommand { return updateFlagCommand(id, 2, "false") }, nil, domain.ErrFlagChanged},
		{"changed during the update", func(id uint64) domain.UpdateFlagCommand { return updateFlagCommand(id, 1, "false") }, domain.ErrNotFound, domain.ErrFlagChanged},
		{"value of another type", func(id uint64) domain.UpdateFlagCommand { return updateFlagCommand(id, 1, `"false"`) }, nil, domain.ErrInvalidInput},
		{"another environment", func(id uint64) domain.UpdateFlagCommand {
			c := updateFlagCommand(id, 1, "false")
			c.EnvironmentId = 5
			return c
		}, nil, domain.ErrNotFound},
		{"missing flag", func(id uint64) domain.UpdateFlagCommand { return updateFlagCommand(id+1, 1, "false") }, nil, domain.ErrNotFound},
		{"malformed expression", func(id uint64) domain.UpdateFlagCommand {
			c := updateFlagCommand(id, 1, "false")
			c.Expression = new("Rider.age >")
			return c
		}, nil, domain.ErrInvalidRule},
		{"ends before it starts", func(id uint64) domain.UpdateFlagCommand {
			c := updateFlagCommand(id, 1, "false")
			c.EndsAt = &before
			return c
		}, nil, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))
			f.flags.updateErr = tt.updateErr

			_, err := f.svc.Update(context.Background(), tt.command(created.Id))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if stored := f.flags.flags[created.Id]; stored.Version != 1 || stored.Value != "true" {
				t.Fatalf("stored = %+v, want it unchanged", stored)
			}
		})
	}
}

func TestToggleFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	toggled, err := f.svc.Toggle(context.Background(), domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Enabled: true})
	if err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	if !toggled.Enabled || toggled.Version != 1 || *toggled.UpdatedBy != 6 {
		t.Fatalf("toggled = %+v, want enabled by user 6 at version 1", toggled)
	}
	if _, err := f.svc.Toggle(context.Background(), domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Toggle in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !f.flags.flags[created.Id].IsDeleted {
		t.Fatalf("flag = %+v, want deleted", f.flags.flags[created.Id])
	}
	if _, err := f.svc.Get(context.Background(), domain.GetFlagQuery{EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

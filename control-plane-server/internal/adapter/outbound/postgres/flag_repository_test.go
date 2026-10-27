package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestFlagRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	production := newEnvironment(t, pool, user.Id, checkout.Id, "production")
	staging := newEnvironment(t, pool, user.Id, checkout.Id, "staging")
	elsewhere := newEnvironment(t, pool, user.Id, search.Id, "production")

	startsAt := time.Now().UTC().Truncate(time.Microsecond)
	newFlag := func(environmentId uint64, key string) domain.Flag {
		return domain.Flag{EnvironmentId: environmentId, Key: key, Name: "Dark mode", Type: domain.BOOLEAN, Value: "true", StartsAt: startsAt, Version: 1, CreatedBy: user.Id, CreatedAt: startsAt}
	}
	create := func(environmentId uint64, key string) domain.Flag {
		t.Helper()
		flag, err := flags.Create(ctx, newFlag(environmentId, key))
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}

	dark := create(production.Id, "dark")
	if dark.Id == 0 || dark.Version != 1 || dark.Enabled || dark.Value != "true" || !dark.StartsAt.Equal(startsAt) || dark.UpdatedAt != nil {
		t.Fatalf("created = %+v", dark)
	}
	create(production.Id, "checkout")
	create(staging.Id, "dark")
	create(elsewhere.Id, "dark")
	if _, err := flags.Create(ctx, newFlag(production.Id, "dark")); !errors.Is(err, domain.ErrFlagKeyTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrFlagKeyTaken)
	}

	found, err := items(flags.FindByEnvironment(ctx, production.Id, firstPage))
	if err != nil || len(found) != 2 || found[0].Key != "dark" || found[1].Key != "checkout" {
		t.Fatalf("FindByEnvironment = %+v, %v, want dark and checkout in id order", found, err)
	}
	if got, err := flags.FindById(ctx, production.Id, dark.Id); err != nil || got.Key != "dark" {
		t.Fatalf("FindById = %+v, %v, want dark", got, err)
	}
	if _, err := flags.FindById(ctx, staging.Id, dark.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another environment err = %v, want %v", err, domain.ErrNotFound)
	}

	toggled, err := flags.Toggle(ctx, production.Id, dark.Id, true, user.Id)
	if err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	if !toggled.Enabled || toggled.Version != 1 || *toggled.UpdatedBy != user.Id || toggled.UpdatedAt == nil {
		t.Fatalf("toggled = %+v, want enabled by the user at version 1", toggled)
	}
	if _, err := flags.Toggle(ctx, staging.Id, dark.Id, false, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Toggle through another environment err = %v, want %v", err, domain.ErrNotFound)
	}

	endsAt := startsAt.Add(time.Hour)
	change := dark
	change.Name, change.Expression, change.Value, change.EndsAt, change.UpdatedBy = "Night mode", new("Rider.age > 20"), "false", &endsAt, &user.Id
	change.Key, change.Type = "ignored", domain.STRING
	updated, err := flags.Update(ctx, change)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Night mode" || *updated.Expression != "Rider.age > 20" || updated.Value != "false" || !updated.EndsAt.Equal(endsAt) {
		t.Fatalf("updated = %+v, want the new fields", updated)
	}
	if !updated.Enabled {
		t.Fatalf("updated = %+v, want it to stay enabled", updated)
	}
	if updated.Key != "dark" || updated.Type != domain.BOOLEAN || updated.Version != 2 || updated.UpdatedAt == nil {
		t.Fatalf("updated = %+v, want the original key and type at version 2", updated)
	}
	if _, err := flags.Update(ctx, change); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update with a stale version err = %v, want %v", err, domain.ErrNotFound)
	}
	moved := updated
	moved.EnvironmentId = staging.Id
	if _, err := flags.Update(ctx, moved); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update through another environment err = %v, want %v", err, domain.ErrNotFound)
	}

	if _, err := flags.Delete(ctx, staging.Id, dark.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete through another environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := flags.Delete(ctx, production.Id, dark.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := flags.FindById(ctx, production.Id, dark.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := flags.Update(ctx, updated); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := flags.Toggle(ctx, production.Id, dark.Id, false, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Toggle after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	create(production.Id, "dark")

	if err := flags.DeleteByEnvironment(ctx, production.Id, user.Id); err != nil {
		t.Fatalf("DeleteByEnvironment: %v", err)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, production.Id, firstPage)); len(found) != 0 {
		t.Fatalf("FindByEnvironment after DeleteByEnvironment = %+v, want none", found)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, staging.Id, firstPage)); len(found) != 1 {
		t.Fatalf("staging FindByEnvironment = %+v, want its flag untouched", found)
	}

	if err := flags.DeleteByProject(ctx, checkout.Id, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, staging.Id, firstPage)); len(found) != 0 {
		t.Fatalf("staging FindByEnvironment after DeleteByProject = %+v, want none", found)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, elsewhere.Id, firstPage)); len(found) != 1 {
		t.Fatalf("other project FindByEnvironment = %+v, want its flag untouched", found)
	}
}

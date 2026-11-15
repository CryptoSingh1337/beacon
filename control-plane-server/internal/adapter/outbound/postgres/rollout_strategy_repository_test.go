package postgres

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestRolloutStrategyRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	strategies := NewRolloutStrategyRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	at := time.Now().UTC().Truncate(time.Microsecond)
	gradual := domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Steps: []domain.RolloutStep{{AfterMinutes: 0, Percentage: 10}, {AfterMinutes: 2880, Percentage: 25.5}}}
	strategy := func(projectId uint64, name string) domain.RolloutStrategy {
		return domain.RolloutStrategy{ProjectId: projectId, Name: name, Type: domain.GRADUAL, Config: gradual, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}

	weekly := strategy(checkout.Id, "Weekly ramp")
	weekly.Description = new("Ten percent, then a quarter")
	created, err := strategies.Create(ctx, weekly)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || created.Name != "Weekly ramp" || *created.Description != "Ten percent, then a quarter" || created.Type != domain.GRADUAL ||
		!reflect.DeepEqual(created.Config, gradual) || created.Version != 1 || !created.CreatedAt.Equal(at) {
		t.Fatalf("created = %+v", created)
	}
	if _, err := strategies.Create(ctx, strategy(checkout.Id, "WEEKLY RAMP")); !errors.Is(err, domain.ErrRolloutStrategyNameTaken) {
		t.Fatalf("Create with the name in another case err = %v, want %v", err, domain.ErrRolloutStrategyNameTaken)
	}
	if _, err := strategies.Create(ctx, strategy(search.Id, "Weekly ramp")); err != nil {
		t.Fatalf("Create in another project: %v", err)
	}

	found, err := strategies.FindById(ctx, checkout.Id, created.Id)
	if err != nil || !reflect.DeepEqual(found.Config, gradual) {
		t.Fatalf("FindById = %+v, %v, want the gradual config", found, err)
	}
	if _, err := strategies.FindById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	percentage := domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(0.0)}
	created.Name, created.Description, created.Type, created.Config, created.UpdatedBy = "Nobody yet", nil, domain.PERCENTAGE, percentage, &user.Id
	updated, err := strategies.Update(ctx, created)
	if err != nil || updated.Name != "Nobody yet" || updated.Description != nil || updated.Type != domain.PERCENTAGE ||
		!reflect.DeepEqual(updated.Config, percentage) || updated.Version != 2 || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new fields at version 2", updated, err)
	}
	if _, err := strategies.Update(ctx, created); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update with the stale version 1 err = %v, want %v", err, domain.ErrNotFound)
	}

	second, err := strategies.Create(ctx, strategy(checkout.Id, "Second"))
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	page, err := strategies.FindPageByProject(ctx, checkout.Id, domain.PageRequest{Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Id != created.Id || page.NextCursor == nil {
		t.Fatalf("first page = %+v, %v, want the first strategy and a cursor", page, err)
	}
	page, err = strategies.FindPageByProject(ctx, checkout.Id, domain.PageRequest{Cursor: *page.NextCursor, Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Id != second.Id || page.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want the second strategy and no cursor", page, err)
	}

	if _, err := strategies.Delete(ctx, search.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete from another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := strategies.Delete(ctx, checkout.Id, created.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := strategies.Delete(ctx, checkout.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := strategies.Create(ctx, strategy(checkout.Id, "Nobody yet")); err != nil {
		t.Fatalf("Create after Delete: %v, want the name freed", err)
	}

	if err := strategies.DeleteByProjects(ctx, []uint64{checkout.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	left, err := strategies.FindPageByProject(ctx, checkout.Id, domain.PageRequest{Limit: 50})
	if err != nil || len(left.Items) != 0 {
		t.Fatalf("after DeleteByProject = %+v, %v, want none", left, err)
	}
	others, err := strategies.FindPageByProject(ctx, search.Id, domain.PageRequest{Limit: 50})
	if err != nil || len(others.Items) != 1 {
		t.Fatalf("other project = %+v, %v, want its strategy kept", others, err)
	}
}

func TestFlagRepository_Rollout(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	versions := NewFlagVersionRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	at := time.Now().UTC().Truncate(time.Microsecond)

	starts := at.Add(time.Hour)
	gradual := &domain.FlagRollout{Type: domain.GRADUAL, StartsAt: &starts,
		Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Steps: []domain.RolloutStep{{AfterMinutes: 0, Percentage: 10}, {AfterMinutes: 60, Percentage: 100}}}}
	created, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: "dark", Name: "Dark", Type: domain.BOOLEAN, Rules: []domain.FlagRule{}, Rollout: gradual, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	found, err := flags.FindById(ctx, production.Id, created.Id)
	if err != nil || !sameRollout(created.Rollout, gradual) || !sameRollout(found.Rollout, gradual) {
		t.Fatalf("FindById rollout = %+v, %v, want %+v", found.Rollout, err, gradual)
	}

	percentage := &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(25.0)}}
	created.Rollout, created.UpdatedBy = percentage, &user.Id
	updated, err := flags.Update(ctx, created)
	if err != nil || !sameRollout(updated.Rollout, percentage) || updated.Version != 2 {
		t.Fatalf("Update rollout = %+v, %v, want %+v at version 2", updated.Rollout, err, percentage)
	}
	if err := versions.Create(ctx, []domain.FlagVersion{{FlagId: updated.Id, Version: 2, CreatedBy: user.Id, CreatedAt: at,
		Snapshot: domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "Dark", Rules: []domain.FlagRule{}, Rollout: gradual, StartsAt: at}}}); err != nil {
		t.Fatalf("Create version: %v", err)
	}
	version, err := versions.FindByVersion(ctx, updated.Id, 2)
	if err != nil || !sameRollout(version.Snapshot.Rollout, gradual) {
		t.Fatalf("snapshot rollout = %+v, %v, want %+v", version.Snapshot.Rollout, err, gradual)
	}

	updated.Rollout, updated.UpdatedBy = nil, &user.Id
	cleared, err := flags.Update(ctx, updated)
	if err != nil || cleared.Rollout != nil {
		t.Fatalf("Update clearing the rollout = %+v, %v, want none", cleared.Rollout, err)
	}
	var stored *string
	if err := pool.QueryRow(ctx, `SELECT rollout::text FROM flags WHERE id = $1`, cleared.Id).Scan(&stored); err != nil || stored != nil {
		t.Fatalf("stored rollout = %v, %v, want SQL NULL", stored, err)
	}
}

func sameRollout(got *domain.FlagRollout, want *domain.FlagRollout) bool {
	if got == nil || want == nil {
		return got == want
	}
	if (got.StartsAt == nil) != (want.StartsAt == nil) || (got.StartsAt != nil && !got.StartsAt.Equal(*want.StartsAt)) {
		return false
	}
	return got.Type == want.Type && reflect.DeepEqual(got.Config, want.Config)
}

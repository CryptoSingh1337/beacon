package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestFlagVersionRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bobUser := newUser("bob@example.com")
	bobUser.Name = "Bob"
	bob, err := NewUserRepository(pool).Create(ctx, bobUser)
	if err != nil {
		t.Fatalf("Create bob: %v", err)
	}
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	flags := NewFlagRepository(pool)
	versions := NewFlagVersionRepository(pool)

	now := time.Now().UTC().Truncate(time.Microsecond)
	newFlag := func(key string) domain.Flag {
		t.Helper()
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: key, Name: key, Type: domain.JSON, Rules: []domain.FlagRule{}, StartsAt: now, Version: 1, CreatedBy: alice.Id, CreatedAt: now})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	dark, other := newFlag("dark"), newFlag("other")

	endsAt := now.Add(time.Hour)
	first := domain.FlagVersion{FlagId: dark.Id, Version: 1, CreatedBy: alice.Id, CreatedAt: now, Snapshot: domain.FlagSnapshot{
		Schema:      domain.FlagSnapshotSchema,
		Name:        "Dark mode",
		Description: new("Dark"),
		Rules:       []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: `{"theme":"dark","size":2}`}, {Id: "r2", Value: `{"theme":"light"}`}},
		StartsAt:    now,
		EndsAt:      &endsAt,
	}}
	second := domain.FlagVersion{FlagId: dark.Id, Version: 2, CreatedBy: bob.Id, CreatedAt: now.Add(time.Minute), Snapshot: domain.FlagSnapshot{
		Schema:   domain.FlagSnapshotSchema,
		Name:     "Night mode",
		Rules:    []domain.FlagRule{},
		StartsAt: now,
	}}
	for _, version := range []domain.FlagVersion{first, second, {FlagId: other.Id, Version: 1, CreatedBy: alice.Id, CreatedAt: now, Snapshot: second.Snapshot}} {
		if err := versions.Create(ctx, version); err != nil {
			t.Fatalf("Create version %d of flag %d: %v", version.Version, version.FlagId, err)
		}
	}
	if err := versions.Create(ctx, first); err == nil {
		t.Fatalf("Create of a repeated version succeeded, want an error")
	}

	got, err := versions.FindByVersion(ctx, dark.Id, 1)
	if err != nil {
		t.Fatalf("FindByVersion: %v", err)
	}
	if got.Id == 0 || got.FlagId != dark.Id || got.Version != 1 || got.CreatedBy != alice.Id || !got.CreatedAt.Equal(now) {
		t.Fatalf("FindByVersion = %+v, want version 1 by alice", got)
	}
	snapshot := got.Snapshot
	if snapshot.Schema != domain.FlagSnapshotSchema || snapshot.Name != "Dark mode" || *snapshot.Description != "Dark" || !snapshot.StartsAt.Equal(now) || !snapshot.EndsAt.Equal(endsAt) {
		t.Fatalf("snapshot = %+v, want version 1's fields", snapshot)
	}
	if !sameRules(snapshot.Rules, first.Snapshot.Rules) {
		t.Fatalf("rules = %+v, want %+v", snapshot.Rules, first.Snapshot.Rules)
	}
	if _, err := versions.FindByVersion(ctx, dark.Id, 3); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByVersion of a missing version err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := versions.FindByVersion(ctx, dark.Id, 1<<40); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByVersion past INTEGER err = %v, want %v", err, domain.ErrNotFound)
	}

	page, err := versions.FindByFlag(ctx, dark.Id, firstPage)
	if err != nil {
		t.Fatalf("FindByFlag: %v", err)
	}
	if len(page.Items) != 2 || page.NextCursor != nil {
		t.Fatalf("FindByFlag = %+v, want dark's two versions on one page", page)
	}
	newest, oldest := page.Items[0], page.Items[1]
	if newest.Version != 2 || newest.CreatedBy != "Bob" || newest.Snapshot.Name != "Night mode" || newest.Snapshot.Description != nil || newest.Snapshot.EndsAt != nil || len(newest.Snapshot.Rules) != 0 {
		t.Fatalf("newest = %+v, want version 2 with its author's name", newest)
	}
	if oldest.Version != 1 || oldest.CreatedBy != "Alice" || !oldest.CreatedAt.Equal(now) || !sameRules(oldest.Snapshot.Rules, first.Snapshot.Rules) {
		t.Fatalf("oldest = %+v, want version 1", oldest)
	}
	if found, _ := items(versions.FindByFlag(ctx, dark.Id, domain.PageRequest{Cursor: 1 << 40, Limit: 10})); len(found) != 2 {
		t.Fatalf("FindByFlag from a cursor past INTEGER = %+v, want both versions", found)
	}

	if _, err := flags.Delete(ctx, production.Id, dark.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if found, _ := items(versions.FindByFlag(ctx, dark.Id, firstPage)); len(found) != 2 {
		t.Fatalf("FindByFlag after the flag's Delete = %+v, want its versions kept", found)
	}
}

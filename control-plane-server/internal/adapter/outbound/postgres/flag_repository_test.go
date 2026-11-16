package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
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
		return domain.Flag{EnvironmentId: environmentId, Key: key, Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Id: "r1", Value: "true"}}, StartsAt: startsAt, Version: 1, CreatedBy: user.Id, CreatedAt: startsAt}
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
	if dark.Id == 0 || dark.Version != 1 || dark.Enabled || !sameRules(dark.Rules, []domain.FlagRule{{Id: "r1", Value: "true"}}) || !dark.StartsAt.Equal(startsAt) || dark.UpdatedAt != nil {
		t.Fatalf("created = %+v", dark)
	}
	create(production.Id, "checkout")
	create(staging.Id, "dark")
	create(elsewhere.Id, "dark")
	if _, err := flags.Create(ctx, newFlag(production.Id, "dark")); !errors.Is(err, domain.ErrFlagKeyTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrFlagKeyTaken)
	}

	found, err := items(flags.FindByEnvironment(ctx, production.Id, domain.FlagFilter{}, firstPage))
	if err != nil || len(found) != 2 || found[0].Key != "dark" || found[1].Key != "checkout" {
		t.Fatalf("FindByEnvironment = %+v, %v, want dark and checkout in id order", found, err)
	}
	if got, err := flags.FindById(ctx, production.Id, dark.Id); err != nil || got.Key != "dark" {
		t.Fatalf("FindById = %+v, %v, want dark", got, err)
	}
	if _, err := flags.FindById(ctx, staging.Id, dark.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another environment err = %v, want %v", err, domain.ErrNotFound)
	}

	toggled, err := flags.Patch(ctx, production.Id, dark.Id, domain.FlagPatch{Enabled: new(true)}, user.Id)
	if err != nil {
		t.Fatalf("Patch: %v", err)
	}
	if !toggled.Enabled || toggled.Version != 1 || *toggled.UpdatedBy != user.Id || toggled.UpdatedAt == nil {
		t.Fatalf("toggled = %+v, want enabled by the user at version 1", toggled)
	}
	if _, err := flags.Patch(ctx, staging.Id, dark.Id, domain.FlagPatch{Enabled: new(false)}, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Patch through another environment err = %v, want %v", err, domain.ErrNotFound)
	}

	endsAt := startsAt.Add(time.Hour)
	change := dark
	rules := []domain.FlagRule{{Id: "r2", Expression: new("Rider.age > 20"), Value: "false"}, {Id: "r1", Value: "true"}}
	change.Name, change.Rules, change.EndsAt, change.UpdatedBy = "Night mode", rules, &endsAt, &user.Id
	change.Key, change.Type = "ignored", domain.STRING
	updated, err := flags.Update(ctx, change)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Night mode" || !sameRules(updated.Rules, rules) || !updated.EndsAt.Equal(endsAt) {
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
	if _, err := flags.Patch(ctx, production.Id, dark.Id, domain.FlagPatch{Enabled: new(false)}, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Patch after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	create(production.Id, "dark")

	if err := flags.DeleteByEnvironment(ctx, production.Id, user.Id); err != nil {
		t.Fatalf("DeleteByEnvironment: %v", err)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, production.Id, domain.FlagFilter{}, firstPage)); len(found) != 0 {
		t.Fatalf("FindByEnvironment after DeleteByEnvironment = %+v, want none", found)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, staging.Id, domain.FlagFilter{}, firstPage)); len(found) != 1 {
		t.Fatalf("staging FindByEnvironment = %+v, want its flag untouched", found)
	}

	if err := flags.DeleteByProjects(ctx, []uint64{checkout.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, staging.Id, domain.FlagFilter{}, firstPage)); len(found) != 0 {
		t.Fatalf("staging FindByEnvironment after DeleteByProject = %+v, want none", found)
	}
	if found, _ := items(flags.FindByEnvironment(ctx, elsewhere.Id, domain.FlagFilter{}, firstPage)); len(found) != 1 {
		t.Fatalf("other project FindByEnvironment = %+v, want its flag untouched", found)
	}
}

func TestFlagRepository_Rules(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")

	at := time.Now().UTC().Truncate(time.Microsecond)
	rules := []domain.FlagRule{
		{Id: "r1", Expression: new(`Rider.city == "Bangalore"`), Value: `{"theme":"blue","sizes":[1,null],"a":{}}`},
		{Id: "r2", Expression: new("Rider.age > 60"), Value: `[]`},
		{Id: "r3", Value: `{"theme":"classic"}`},
	}
	created, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: "theme", Name: "Theme", Type: domain.JSON, Rules: rules, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	found, err := flags.FindById(ctx, production.Id, created.Id)
	if err != nil || !sameRules(created.Rules, rules) || !sameRules(found.Rules, rules) {
		t.Fatalf("FindById rules = %+v, %v, want %+v in order", found.Rules, err, rules)
	}

	untargeted, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: "plain", Name: "Plain", Type: domain.BOOLEAN, Rules: []domain.FlagRule{}, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
	if err != nil || untargeted.Rules == nil || len(untargeted.Rules) != 0 {
		t.Fatalf("Create without rules = %+v, %v, want an empty list", untargeted.Rules, err)
	}
	cleared := created
	cleared.Rules, cleared.UpdatedBy = []domain.FlagRule{}, &user.Id
	if updated, err := flags.Update(ctx, cleared); err != nil || updated.Rules == nil || len(updated.Rules) != 0 {
		t.Fatalf("Update clearing rules = %+v, %v, want an empty list", updated.Rules, err)
	}
}

func sameRules(got []domain.FlagRule, want []domain.FlagRule) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].Id != want[i].Id || !reflect.DeepEqual(got[i].Expression, want[i].Expression) {
			return false
		}
		var gotValue, wantValue any
		if json.Unmarshal([]byte(got[i].Value), &gotValue) != nil || json.Unmarshal([]byte(want[i].Value), &wantValue) != nil {
			return false
		}
		if !reflect.DeepEqual(gotValue, wantValue) {
			return false
		}
	}
	return true
}

func TestFlagRepository_FindByAttribute(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")

	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(environmentId uint64, key string, attributePaths []string, segmentKeys ...string) domain.Flag {
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: environmentId, Key: key, Name: key, Type: domain.STRING, Rules: []domain.FlagRule{}, SegmentKeys: segmentKeys, AttributePaths: attributePaths, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	first := create(production.Id, "first", []string{"Rider.age", "Rider.city"})
	create(staging.Id, "staging", []string{"Rider.city"})
	create(production.Id, "near", []string{"Rider.cityCode"}, "staff-2")
	deleted := create(production.Id, "deleted", []string{"Rider.city"})
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	pune := create(production.Id, "pune", []string{"Rider.age"}, "pune-riders")

	found, err := flags.FindByAttribute(ctx, []uint64{production.Id}, "Rider.city", nil, firstPage)
	if err != nil || found.NextCursor != nil || len(found.Items) != 1 || found.Items[0] != (domain.FlagRef{Id: first.Id, Key: "first", Name: "first", EnvironmentId: production.Id}) {
		t.Fatalf("FindByAttribute = %+v, %v, want flag %d only", found, err, first.Id)
	}
	found, err = flags.FindByAttribute(ctx, []uint64{production.Id}, "Rider.city", []string{"staff", "pune-riders"}, firstPage)
	if err != nil || len(found.Items) != 2 || found.Items[0].Id != first.Id || found.Items[1].Id != pune.Id {
		t.Fatalf("FindByAttribute with segments = %+v, %v, want flags %d and %d", found, err, first.Id, pune.Id)
	}
	found, err = flags.FindByAttribute(ctx, []uint64{production.Id, staging.Id}, "Rider.city", []string{"pune-riders"}, domain.PageRequest{Cursor: first.Id, Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Key != "staging" || found.NextCursor == nil {
		t.Fatalf("FindByAttribute page = %+v, %v, want staging and a next cursor", found, err)
	}
	if none, err := flags.FindByAttribute(ctx, []uint64{}, "Rider.city", []string{"pune-riders"}, firstPage); err != nil || len(none.Items) != 0 {
		t.Fatalf("FindByAttribute without environments = %+v, %v, want none", none, err)
	}

	pune.SegmentKeys, pune.AttributePaths, pune.UpdatedBy = nil, []string{"Rider.city"}, &user.Id
	updated, err := flags.Update(ctx, pune)
	if err != nil || updated.SegmentKeys == nil || len(updated.SegmentKeys) != 0 || !slices.Equal(updated.AttributePaths, []string{"Rider.city"}) {
		t.Fatalf("Update = %+v, %v, want the references replaced", updated, err)
	}
	found, err = flags.FindByAttribute(ctx, []uint64{production.Id}, "Rider.city", []string{"pune-riders"}, firstPage)
	if err != nil || len(found.Items) != 2 || found.Items[1].Id != pune.Id {
		t.Fatalf("FindByAttribute after Update = %+v, %v, want flag %d found by its new path", found, err, pune.Id)
	}
}

func TestFlagRepository_SearchTagsAndArchive(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")

	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(environmentId uint64, key string, name string, tags ...string) domain.Flag {
		t.Helper()
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: environmentId, Key: key, Name: name, Type: domain.BOOLEAN, Tags: tags, Temporary: true, Rules: []domain.FlagRule{}, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	checkout := create(production.Id, "new-checkout", "New checkout", "checkout", "pricing")
	surge := create(production.Id, "surge-banner", "Surge banner copy", "pricing")
	tiles := create(production.Id, "dark-map-tiles", "Dark map tiles")
	create(staging.Id, "new-checkout", "New checkout", "beta")
	deleted := create(production.Id, "old-promo", "Old promo", "promos")
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !reflect.DeepEqual(checkout.Tags, []string{"checkout", "pricing"}) || !checkout.Temporary || checkout.ArchivedAt != nil {
		t.Fatalf("created = %+v, want its tags, temporary and active", checkout)
	}
	if tiles.Tags == nil || len(tiles.Tags) != 0 {
		t.Fatalf("created = %+v, want an empty tag list", tiles)
	}

	keys := func(filter domain.FlagFilter) []string {
		t.Helper()
		found, err := items(flags.FindByEnvironment(ctx, production.Id, filter, firstPage))
		if err != nil {
			t.Fatalf("FindByEnvironment %+v: %v", filter, err)
		}
		keys := []string{}
		for _, flag := range found {
			keys = append(keys, flag.Key)
		}
		return keys
	}
	tests := []struct {
		name   string
		filter domain.FlagFilter
		want   []string
	}{
		{"no filter", domain.FlagFilter{}, []string{"new-checkout", "surge-banner", "dark-map-tiles"}},
		{"key", domain.FlagFilter{Search: "MAP-t"}, []string{"dark-map-tiles"}},
		{"name in any case", domain.FlagFilter{Search: "banner COPY"}, []string{"surge-banner"}},
		{"key or name", domain.FlagFilter{Search: "check"}, []string{"new-checkout"}},
		{"percent is literal", domain.FlagFilter{Search: "%"}, []string{}},
		{"underscore is literal", domain.FlagFilter{Search: "_"}, []string{}},
		{"tag", domain.FlagFilter{Tags: []string{"pricing"}}, []string{"new-checkout", "surge-banner"}},
		{"every tag", domain.FlagFilter{Tags: []string{"pricing", "checkout"}}, []string{"new-checkout"}},
		{"tag of another environment", domain.FlagFilter{Tags: []string{"beta"}}, []string{}},
		{"tag of a deleted flag", domain.FlagFilter{Tags: []string{"promos"}}, []string{}},
		{"search and tag", domain.FlagFilter{Search: "surge", Tags: []string{"pricing"}}, []string{"surge-banner"}},
		{"archived", domain.FlagFilter{Archived: true}, []string{}},
	}
	for _, tt := range tests {
		if got := keys(tt.filter); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("%s: keys = %v, want %v", tt.name, got, tt.want)
		}
	}
	if tags, err := flags.FindTags(ctx, production.Id); err != nil || !reflect.DeepEqual(tags, []string{"checkout", "pricing"}) {
		t.Fatalf("FindTags = %v, %v, want checkout and pricing once each", tags, err)
	}
	if tags, err := flags.FindTags(ctx, staging.Id); err != nil || !reflect.DeepEqual(tags, []string{"beta"}) {
		t.Fatalf("staging FindTags = %v, %v, want beta", tags, err)
	}

	patched, err := flags.Patch(ctx, production.Id, tiles.Id, domain.FlagPatch{Tags: []string{"maps"}}, user.Id)
	if err != nil || !reflect.DeepEqual(patched.Tags, []string{"maps"}) || patched.Enabled || !patched.Temporary || patched.Version != 1 || *patched.UpdatedBy != user.Id {
		t.Fatalf("Patch tags = %+v, %v, want only the tags changed", patched, err)
	}
	patched, err = flags.Patch(ctx, production.Id, tiles.Id, domain.FlagPatch{Temporary: new(false)}, user.Id)
	if err != nil || !reflect.DeepEqual(patched.Tags, []string{"maps"}) || patched.Enabled || patched.Temporary {
		t.Fatalf("Patch temporary = %+v, %v, want only the mark changed", patched, err)
	}
	patched, err = flags.Patch(ctx, production.Id, tiles.Id, domain.FlagPatch{Enabled: new(true), Tags: []string{}}, user.Id)
	if err != nil || patched.Tags == nil || len(patched.Tags) != 0 || !patched.Enabled || patched.Temporary || patched.Version != 1 {
		t.Fatalf("Patch enabled and tags = %+v, %v, want it on with no tags", patched, err)
	}

	found, err := flags.FindByIds(ctx, production.Id, []uint64{surge.Id, deleted.Id, checkout.Id, 999999})
	if err != nil || len(found) != 2 || found[0].Id != checkout.Id || found[1].Id != surge.Id {
		t.Fatalf("FindByIds = %+v, %v, want the two live flags in id order", found, err)
	}
	if found, err := flags.FindByIds(ctx, staging.Id, []uint64{checkout.Id}); err != nil || len(found) != 0 {
		t.Fatalf("FindByIds through another environment = %+v, %v, want none", found, err)
	}

	changed, err := flags.Archive(ctx, production.Id, []uint64{surge.Id, checkout.Id}, user.Id)
	if err != nil || len(changed) != 2 || changed[0].Id != checkout.Id || changed[1].Id != surge.Id || changed[0].ArchivedAt == nil {
		t.Fatalf("Archive = %+v, %v, want both flags as archived, in id order", changed, err)
	}
	archived, err := flags.FindById(ctx, production.Id, checkout.Id)
	if err != nil || archived.ArchivedAt == nil || archived.Enabled || archived.Version != 1 || *archived.UpdatedBy != user.Id {
		t.Fatalf("archived = %+v, %v, want it archived at version 1", archived, err)
	}
	if changed, err := flags.Archive(ctx, production.Id, []uint64{checkout.Id}, user.Id); err != nil || len(changed) != 0 {
		t.Fatalf("second Archive = %+v, %v, want no flag changed", changed, err)
	}
	if again, _ := flags.FindById(ctx, production.Id, checkout.Id); !again.ArchivedAt.Equal(*archived.ArchivedAt) {
		t.Fatalf("archived_at = %v, want it kept at %v", again.ArchivedAt, archived.ArchivedAt)
	}
	if changed, err := flags.Archive(ctx, staging.Id, []uint64{tiles.Id}, user.Id); err != nil || len(changed) != 0 {
		t.Fatalf("Archive through another environment = %+v, %v, want no flag changed", changed, err)
	}
	if got := keys(domain.FlagFilter{}); !reflect.DeepEqual(got, []string{"dark-map-tiles"}) {
		t.Fatalf("active keys = %v, want only dark-map-tiles", got)
	}
	if got := keys(domain.FlagFilter{Archived: true}); !reflect.DeepEqual(got, []string{"new-checkout", "surge-banner"}) {
		t.Fatalf("archived keys = %v, want new-checkout and surge-banner", got)
	}
	if got := keys(domain.FlagFilter{Archived: true, Search: "SURGE"}); !reflect.DeepEqual(got, []string{"surge-banner"}) {
		t.Fatalf("archived search = %v, want surge-banner", got)
	}
	if tags, err := flags.FindTags(ctx, production.Id); err != nil || !reflect.DeepEqual(tags, []string{"checkout", "pricing"}) {
		t.Fatalf("FindTags with archived flags = %v, %v, want their tags kept", tags, err)
	}

	change := archived
	change.Name, change.UpdatedBy = "Renamed", &user.Id
	if _, err := flags.Update(ctx, change); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update of an archived flag err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := flags.Patch(ctx, production.Id, checkout.Id, domain.FlagPatch{Enabled: new(true)}, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Patch of an archived flag err = %v, want %v", err, domain.ErrNotFound)
	}
	if got, _ := flags.FindById(ctx, production.Id, checkout.Id); got.Name != "New checkout" || got.Enabled {
		t.Fatalf("archived = %+v, want it unchanged", got)
	}

	if changed, err := flags.Unarchive(ctx, production.Id, []uint64{checkout.Id, tiles.Id}, user.Id); err != nil || len(changed) != 1 || changed[0].Id != checkout.Id || changed[0].ArchivedAt != nil {
		t.Fatalf("Unarchive = %+v, %v, want only checkout, as active", changed, err)
	}
	if got, _ := flags.FindById(ctx, production.Id, checkout.Id); got.ArchivedAt != nil || got.Enabled {
		t.Fatalf("unarchived = %+v, want it active and still off", got)
	}
	if got := keys(domain.FlagFilter{}); !reflect.DeepEqual(got, []string{"new-checkout", "dark-map-tiles"}) {
		t.Fatalf("active keys = %v, want new-checkout and dark-map-tiles", got)
	}
	if got := keys(domain.FlagFilter{Archived: true}); !reflect.DeepEqual(got, []string{"surge-banner"}) {
		t.Fatalf("archived keys = %v, want surge-banner", got)
	}
}

func TestFlagRepository_FindComparison(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")

	at := time.Now().UTC().Truncate(time.Microsecond)
	later := at.Add(time.Hour)
	base := func(environmentId uint64, key string) domain.Flag {
		return domain.Flag{EnvironmentId: environmentId, Key: key, Name: "Checkout", Description: new("Copy"), Type: domain.BOOLEAN, Tags: []string{"pricing"}, Temporary: true,
			Rules: []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: "true"}}, Rollout: ramp(10, at), StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}
	create := func(flag domain.Flag) domain.Flag {
		t.Helper()
		created, err := flags.Create(ctx, flag)
		if err != nil {
			t.Fatalf("Create %s: %v", flag.Key, err)
		}
		return created
	}
	tests := []struct {
		key     string
		target  func(flag *domain.Flag)
		differs bool
	}{
		{"same", func(*domain.Flag) {}, false},
		{"other-ramp-start", func(flag *domain.Flag) { flag.Rollout = ramp(10, later) }, false},
		{"other-enabled", func(flag *domain.Flag) { flag.Enabled = true }, false},
		{"other-past-start", func(flag *domain.Flag) { flag.StartsAt = at.Add(-time.Hour) }, false},
		{"missing", nil, true},
		{"type", func(flag *domain.Flag) { flag.Type = domain.STRING }, true},
		{"name", func(flag *domain.Flag) { flag.Name = "Old checkout" }, true},
		{"description", func(flag *domain.Flag) { flag.Description = nil }, true},
		{"rules", func(flag *domain.Flag) { flag.Rules[0].Expression = new("Rider.age > 30") }, true},
		{"rule-ids", func(flag *domain.Flag) { flag.Rules[0].Id = "p1" }, true},
		{"rollout", func(flag *domain.Flag) { flag.Rollout = ramp(20, at) }, true},
		{"no-rollout", func(flag *domain.Flag) { flag.Rollout = nil }, true},
		{"starts-at", func(flag *domain.Flag) { flag.StartsAt = later }, true},
		{"ends-at", func(flag *domain.Flag) { flag.EndsAt = &later }, true},
		{"tags", func(flag *domain.Flag) { flag.Tags = []string{} }, true},
		{"temporary", func(flag *domain.Flag) { flag.Temporary = false }, true},
	}
	sourceIds := map[string]uint64{}
	all, differing := []string{}, []string{}
	for _, tt := range tests {
		sourceIds[tt.key] = create(base(staging.Id, tt.key)).Id
		all = append(all, tt.key)
		if tt.differs {
			differing = append(differing, tt.key)
		}
		if tt.target != nil {
			target := base(production.Id, tt.key)
			tt.target(&target)
			create(target)
		}
	}
	archived := create(base(staging.Id, "archived"))
	if _, err := flags.Archive(ctx, staging.Id, []uint64{archived.Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	sourceIds["deleted-target"] = create(base(staging.Id, "deleted-target")).Id
	all, differing = append(all, "deleted-target"), append(differing, "deleted-target")
	gone := create(base(production.Id, "deleted-target"))
	if _, err := flags.Delete(ctx, production.Id, gone.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	create(base(production.Id, "production-only"))

	compared := func(differs bool, page domain.PageRequest) ([]string, *uint64) {
		t.Helper()
		found, err := flags.FindComparison(ctx, staging.Id, production.Id, differs, at.Add(time.Minute), page)
		if err != nil {
			t.Fatalf("FindComparison: %v", err)
		}
		keys := []string{}
		for _, flag := range found.Items {
			if flag.EnvironmentId != staging.Id {
				t.Fatalf("FindComparison returned %+v, want staging's flags", flag)
			}
			keys = append(keys, flag.Key)
		}
		return keys, found.NextCursor
	}
	if got, _ := compared(true, firstPage); !reflect.DeepEqual(got, differing) {
		t.Fatalf("FindComparison differs = %v, want %v", got, differing)
	}
	if got, _ := compared(false, firstPage); !reflect.DeepEqual(got, all) {
		t.Fatalf("FindComparison = %v, want every active staging flag %v", got, all)
	}
	first, cursor := compared(true, domain.PageRequest{Limit: 2})
	if !reflect.DeepEqual(first, differing[:2]) || cursor == nil || *cursor != sourceIds[differing[1]] {
		t.Fatalf("first page = %v with cursor %v, want %v and a cursor at %s", first, cursor, differing[:2], differing[1])
	}
	if second, _ := compared(true, domain.PageRequest{Cursor: *cursor, Limit: 2}); !reflect.DeepEqual(second, differing[2:4]) {
		t.Fatalf("second page = %v, want %v", second, differing[2:4])
	}

	found, err := flags.FindByKeys(ctx, production.Id, []string{"name", "missing", "deleted-target", "same"})
	if err != nil || len(found) != 2 || found[0].Key != "same" || found[1].Key != "name" || found[0].EnvironmentId != production.Id {
		t.Fatalf("FindByKeys = %+v, %v, want production's same and name in id order", found, err)
	}
	if none, err := flags.FindByKeys(ctx, production.Id, []string{}); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("FindByKeys without keys = %+v, %v, want an empty list", none, err)
	}
}

func TestFlagRepository_RolloutStartsAtInUTC(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")

	at := time.Now().UTC().Truncate(time.Microsecond)
	ist := at.In(time.FixedZone("IST", 19800))
	created, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{}, Rollout: ramp(10, ist), StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT rollout ->> 'starts_at' FROM flags WHERE id = $1`, created.Id).Scan(&stored); err != nil {
		t.Fatalf("reading the stored starts_at: %v", err)
	}
	if stored != at.Format(time.RFC3339Nano) {
		t.Fatalf("stored starts_at = %q, want %q", stored, at.Format(time.RFC3339Nano))
	}

	if _, err := pool.Exec(ctx, `UPDATE flags SET rollout = rollout || jsonb_build_object('starts_at', $2::text) WHERE id = $1`, created.Id, ist.Format(time.RFC3339Nano)); err != nil {
		t.Fatalf("storing an offset starts_at: %v", err)
	}
	found, err := flags.FindById(ctx, production.Id, created.Id)
	if err != nil {
		t.Fatalf("FindById: %v", err)
	}
	if !sameUTC(found.Rollout.StartsAt, at) {
		t.Fatalf("starts_at stored with an offset reads as %v, want %v in UTC", found.Rollout.StartsAt, at)
	}
}

func TestFlagRepository_FindByEnvironmentSummary(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")

	at := time.Now().UTC().Truncate(time.Microsecond)
	ist := at.In(time.FixedZone("IST", 19800))
	created, err := flags.Create(ctx, domain.Flag{EnvironmentId: production.Id, Key: "dark", Name: "Dark mode", Description: new("Night theme"), Type: domain.BOOLEAN,
		Tags: []string{"web"}, Temporary: true, Rules: []domain.FlagRule{{Id: "r1", Value: "true"}}, Rollout: ramp(10, at), StartsAt: at, EndsAt: new(at.Add(time.Hour)),
		Version: 1, CreatedBy: user.Id, CreatedAt: at})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := flags.Archive(ctx, production.Id, []uint64{created.Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE flags SET rollout = rollout || jsonb_build_object('starts_at', $2::text) WHERE id = $1`, created.Id, ist.Format(time.RFC3339Nano)); err != nil {
		t.Fatalf("storing an offset starts_at: %v", err)
	}

	found, err := items(flags.FindByEnvironment(ctx, production.Id, domain.FlagFilter{Archived: true}, firstPage))
	if err != nil || len(found) != 1 {
		t.Fatalf("FindByEnvironment = %+v, %v, want the archived flag", found, err)
	}
	got := found[0]
	if got.Id != created.Id || got.EnvironmentId != production.Id || got.Key != "dark" || got.Name != "Dark mode" || got.Description == nil || *got.Description != "Night theme" ||
		got.Type != domain.BOOLEAN || got.Enabled || !slices.Equal(got.Tags, []string{"web"}) || !got.Temporary || !sameRollout(got.Rollout, created.Rollout) ||
		!sameUTC(got.Rollout.StartsAt, at) || !got.StartsAt.Equal(at) || got.EndsAt == nil || !got.EndsAt.Equal(at.Add(time.Hour)) || got.ArchivedAt == nil {
		t.Fatalf("FindByEnvironment = %+v, want the flag's list fields with the rollout start in UTC", got)
	}
}

func ramp(percentage float64, startsAt time.Time) *domain.FlagRollout {
	return &domain.FlagRollout{Type: domain.GRADUAL, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Steps: []domain.RolloutStep{{Percentage: percentage}}}, StartsAt: &startsAt}
}

func sameUTC(got *time.Time, want time.Time) bool {
	return got != nil && got.Location() == time.UTC && got.Equal(want)
}

func TestFlagRepository_CreateManyAndUpdatePromoted(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")

	at := time.Now().UTC().Truncate(time.Microsecond)
	rules := []domain.FlagRule{{Id: "r1", Expression: new(`in segment "staff"`), Value: `{"b":1,"a":2}`}, {Id: "r2", Value: `{"a":1}`}}
	flag := func(key string) domain.Flag {
		return domain.Flag{EnvironmentId: production.Id, Key: key, Name: key, Type: domain.JSON, Tags: []string{"web"}, Temporary: true, Rules: rules,
			SegmentKeys: []string{"staff"}, AttributePaths: []string{"Rider.id"}, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}
	ramped := flag("ramped")
	ramped.Rollout, ramped.Description, ramped.EndsAt = ramp(10, at.In(time.FixedZone("IST", 19800))), new("Ramped"), new(at.Add(time.Hour))
	created, err := flags.CreateMany(ctx, []domain.Flag{ramped, flag("plain"), flag("archived")})
	if err != nil || len(created) != 3 || created[0].Key != "ramped" || created[1].Key != "plain" || created[2].Key != "archived" {
		t.Fatalf("CreateMany = %+v, %v, want three flags in order", created, err)
	}
	found, err := flags.FindById(ctx, production.Id, created[0].Id)
	if err != nil || !sameRules(found.Rules, rules) || !sameRollout(found.Rollout, ramped.Rollout) || !sameUTC(found.Rollout.StartsAt, at) ||
		*found.Description != "Ramped" || !found.EndsAt.Equal(*ramped.EndsAt) || !slices.Equal(found.Tags, []string{"web"}) || !found.Temporary ||
		!slices.Equal(found.SegmentKeys, []string{"staff"}) || !slices.Equal(found.AttributePaths, []string{"Rider.id"}) || found.Version != 1 {
		t.Fatalf("FindById = %+v, %v, want every field of ramped", found, err)
	}
	var nullRollout bool
	if err := pool.QueryRow(ctx, `SELECT rollout IS NULL FROM flags WHERE id = $1`, created[1].Id).Scan(&nullRollout); err != nil || !nullRollout {
		t.Fatalf("plain rollout IS NULL = %v, %v, want SQL NULL rather than JSON null", nullRollout, err)
	}
	if _, err := flags.CreateMany(ctx, []domain.Flag{flag("fresh"), flag("plain")}); !errors.Is(err, domain.ErrFlagKeyTaken) {
		t.Fatalf("CreateMany with a taken key err = %v, want %v", err, domain.ErrFlagKeyTaken)
	}
	if none, err := flags.CreateMany(ctx, nil); err != nil || len(none) != 0 {
		t.Fatalf("CreateMany of none = %+v, %v, want none", none, err)
	}
	if _, err := flags.Archive(ctx, production.Id, []uint64{created[2].Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}

	promoted := created[0]
	promoted.Name, promoted.Tags, promoted.Temporary, promoted.Rules, promoted.Rollout = "Ramped twice", []string{"api"}, false, []domain.FlagRule{}, nil
	promoted.SegmentKeys, promoted.AttributePaths, promoted.UpdatedBy = []string{}, []string{}, &user.Id
	stale := created[1]
	stale.Name, stale.Version, stale.UpdatedBy = "Stale", 7, &user.Id
	archived := created[2]
	archived.Name, archived.UpdatedBy = "Archived", &user.Id
	updated, err := flags.UpdatePromoted(ctx, []domain.Flag{promoted, stale, archived})
	if err != nil || len(updated) != 1 || updated[0].Id != promoted.Id {
		t.Fatalf("UpdatePromoted = %+v, %v, want only the current, active flag", updated, err)
	}
	if got := updated[0]; got.Name != "Ramped twice" || got.Version != 2 || !slices.Equal(got.Tags, []string{"api"}) || got.Temporary || len(got.Rules) != 0 ||
		got.Rollout != nil || len(got.SegmentKeys) != 0 || len(got.AttributePaths) != 0 || *got.UpdatedBy != user.Id {
		t.Fatalf("updated = %+v, want the new config, tags and temporary at version 2", got)
	}
	if plain, _ := flags.FindById(ctx, production.Id, stale.Id); plain.Name != "plain" || plain.Version != 1 {
		t.Fatalf("stale flag = %+v, want it untouched", plain)
	}
	if none, err := flags.UpdatePromoted(ctx, nil); err != nil || len(none) != 0 {
		t.Fatalf("UpdatePromoted of none = %+v, %v, want none", none, err)
	}
}

func TestFlagRepository_FindActiveByEnvironment(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")

	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(environmentId uint64, key string) domain.Flag {
		t.Helper()
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: environmentId, Key: key, Name: key, Type: domain.BOOLEAN, Rules: []domain.FlagRule{}, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	create(production.Id, "new-checkout")
	archived := create(production.Id, "old-banner")
	deleted := create(production.Id, "old-promo")
	create(production.Id, "dark-map-tiles")
	create(staging.Id, "staging-only")
	if _, err := flags.Archive(ctx, production.Id, []uint64{archived.Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	found, err := flags.FindActiveByEnvironment(ctx, production.Id)
	if err != nil {
		t.Fatalf("FindActiveByEnvironment: %v", err)
	}
	keys := []string{}
	for _, flag := range found {
		keys = append(keys, flag.Key)
	}
	if !reflect.DeepEqual(keys, []string{"new-checkout", "dark-map-tiles"}) {
		t.Fatalf("keys = %v, want the live, unarchived production flags in id order", keys)
	}
	if none, err := flags.FindActiveByEnvironment(ctx, 0); err != nil || len(none) != 0 {
		t.Fatalf("FindActiveByEnvironment of no environment = %+v, %v, want none", none, err)
	}
}

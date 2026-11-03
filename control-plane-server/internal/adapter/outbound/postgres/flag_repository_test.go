package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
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

	if err := flags.DeleteByProject(ctx, checkout.Id, user.Id); err != nil {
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

func TestFlagRepository_FindByAttributeText(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")

	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(environmentId uint64, key string, rules ...domain.FlagRule) domain.Flag {
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: environmentId, Key: key, Name: key, Type: domain.STRING, Rules: rules, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	first := create(production.Id, "first", domain.FlagRule{Id: "r1", Expression: new("Rider.age > 20"), Value: `"a"`}, domain.FlagRule{Id: "r2", Expression: new(`Rider.city == "BLR"`), Value: `"b"`})
	create(production.Id, "in-value", domain.FlagRule{Id: "r1", Value: `"Rider.city"`})
	create(production.Id, "in-id", domain.FlagRule{Id: "Rider.city", Expression: new("Rider.age > 20"), Value: `"a"`})
	create(staging.Id, "staging", domain.FlagRule{Id: "r1", Expression: new(`Rider.city == "BLR"`), Value: `"a"`})
	deleted := create(production.Id, "deleted", domain.FlagRule{Id: "r1", Expression: new(`Rider.city == "BLR"`), Value: `"a"`})
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	last := create(production.Id, "last", domain.FlagRule{Id: "r1", Expression: new(`Rider.cityCode == "BLR"`), Value: `"a"`})
	split := create(production.Id, "split")
	split.Rollout, split.UpdatedBy = &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.city", Percentage: new(25.0)}}, &user.Id
	if _, err := flags.Update(ctx, split); err != nil {
		t.Fatalf("Update split: %v", err)
	}
	near := create(production.Id, "near")
	near.Rollout, near.UpdatedBy = &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.cityCode", Percentage: new(25.0)}}, &user.Id
	if _, err := flags.Update(ctx, near); err != nil {
		t.Fatalf("Update near: %v", err)
	}

	found, err := flags.FindByAttributeText(ctx, []uint64{production.Id}, "Rider.city", firstPage)
	if err != nil || found.NextCursor != nil || len(found.Items) != 3 || found.Items[0].Id != first.Id || found.Items[1].Id != last.Id || found.Items[2].Id != split.Id {
		t.Fatalf("FindByAttributeText = %+v, %v, want flags %d, %d and the rollout of %d", found, err, first.Id, last.Id, split.Id)
	}
	found, err = flags.FindByAttributeText(ctx, []uint64{production.Id, staging.Id}, "Rider.city", domain.PageRequest{Cursor: first.Id, Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Key != "staging" || found.NextCursor == nil {
		t.Fatalf("FindByAttributeText page = %+v, %v, want staging and a next cursor", found, err)
	}
	if none, err := flags.FindByAttributeText(ctx, []uint64{}, "Rider.city", firstPage); err != nil || len(none.Items) != 0 {
		t.Fatalf("FindByAttributeText without environments = %+v, %v, want none", none, err)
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

	locked, err := flags.LockByIds(ctx, production.Id, []uint64{surge.Id, deleted.Id, checkout.Id, 999999})
	if err != nil || len(locked) != 2 || locked[0].Id != checkout.Id || locked[1].Id != surge.Id {
		t.Fatalf("LockByIds = %+v, %v, want the two live flags in id order", locked, err)
	}
	if locked, err := flags.LockByIds(ctx, staging.Id, []uint64{checkout.Id}); err != nil || len(locked) != 0 {
		t.Fatalf("LockByIds through another environment = %+v, %v, want none", locked, err)
	}

	if err := flags.Archive(ctx, production.Id, []uint64{checkout.Id, surge.Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	archived, err := flags.FindById(ctx, production.Id, checkout.Id)
	if err != nil || archived.ArchivedAt == nil || archived.Enabled || archived.Version != 1 || *archived.UpdatedBy != user.Id {
		t.Fatalf("archived = %+v, %v, want it archived at version 1", archived, err)
	}
	if err := flags.Archive(ctx, production.Id, []uint64{checkout.Id}, user.Id); err != nil {
		t.Fatalf("second Archive: %v", err)
	}
	if again, _ := flags.FindById(ctx, production.Id, checkout.Id); !again.ArchivedAt.Equal(*archived.ArchivedAt) {
		t.Fatalf("archived_at = %v, want it kept at %v", again.ArchivedAt, archived.ArchivedAt)
	}
	if err := flags.Archive(ctx, staging.Id, []uint64{tiles.Id}, user.Id); err != nil {
		t.Fatalf("Archive through another environment: %v", err)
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

	if err := flags.Unarchive(ctx, production.Id, []uint64{checkout.Id, tiles.Id}, user.Id); err != nil {
		t.Fatalf("Unarchive: %v", err)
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

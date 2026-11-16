package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestSegmentRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	segments := NewSegmentRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	at := time.Now().UTC().Truncate(time.Microsecond)
	segment := func(projectId uint64, key string) domain.Segment {
		return domain.Segment{ProjectId: projectId, Key: key, Name: "Beta riders", Expression: `Rider.beta == true`, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}

	beta := segment(checkout.Id, "beta-riders")
	beta.Description = new("Riders in the beta")
	created, err := segments.Create(ctx, beta)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || created.Key != "beta-riders" || created.Name != "Beta riders" || *created.Description != "Riders in the beta" ||
		created.Expression != `Rider.beta == true` || created.Version != 1 || !created.CreatedAt.Equal(at) {
		t.Fatalf("created = %+v", created)
	}
	if _, err := segments.Create(ctx, segment(checkout.Id, "beta-riders")); !errors.Is(err, domain.ErrSegmentKeyTaken) {
		t.Fatalf("Create with a taken key err = %v, want %v", err, domain.ErrSegmentKeyTaken)
	}
	if _, err := segments.Create(ctx, segment(search.Id, "beta-riders")); err != nil {
		t.Fatalf("Create in another project: %v", err)
	}

	found, err := segments.FindById(ctx, checkout.Id, created.Id)
	if err != nil || found.Key != "beta-riders" {
		t.Fatalf("FindById = %+v, %v", found, err)
	}
	if _, err := segments.FindById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	created.Name, created.Description, created.Expression, created.UpdatedBy = "Beta", nil, `Rider.beta == true and Rider.age > 18`, &user.Id
	updated, err := segments.Update(ctx, created)
	if err != nil || updated.Name != "Beta" || updated.Description != nil || updated.Expression != `Rider.beta == true and Rider.age > 18` ||
		updated.Key != "beta-riders" || updated.Version != 2 || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new fields at version 2", updated, err)
	}
	if _, err := segments.Update(ctx, created); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update with the stale version 1 err = %v, want %v", err, domain.ErrNotFound)
	}

	staff, err := segments.Create(ctx, segment(checkout.Id, "staff"))
	if err != nil {
		t.Fatalf("Create staff: %v", err)
	}
	page, err := segments.FindPageByProject(ctx, checkout.Id, domain.PageRequest{Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Id != created.Id || page.NextCursor == nil {
		t.Fatalf("first page = %+v, %v, want the first segment and a cursor", page, err)
	}
	page, err = segments.FindPageByProject(ctx, checkout.Id, domain.PageRequest{Cursor: *page.NextCursor, Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Id != staff.Id || page.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want staff and no cursor", page, err)
	}

	byKeys, err := segments.FindByKeys(ctx, checkout.Id, []string{"staff", "beta-riders", "vip"})
	if err != nil || len(byKeys) != 2 || byKeys[0].Id != created.Id || byKeys[1].Id != staff.Id {
		t.Fatalf("FindByKeys = %+v, %v, want beta-riders and staff of checkout", byKeys, err)
	}
	if byId, err := segments.FindById(ctx, checkout.Id, staff.Id); err != nil || byId.Key != "staff" {
		t.Fatalf("FindById = %+v, %v, want staff", byId, err)
	}

	if _, err := segments.Delete(ctx, search.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete from another project err = %v, want %v", err, domain.ErrNotFound)
	}
	deleted, err := segments.Delete(ctx, checkout.Id, created.Id, user.Id)
	if err != nil || deleted.Key != "beta-riders" {
		t.Fatalf("Delete = %+v, %v, want the deleted segment", deleted, err)
	}
	if _, err := segments.Delete(ctx, checkout.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	remaining, err := segments.FindByKeys(ctx, checkout.Id, []string{"beta-riders", "staff"})
	if err != nil || len(remaining) != 1 || remaining[0].Id != staff.Id {
		t.Fatalf("FindByKeys = %+v, %v, want only staff after the delete", remaining, err)
	}
	if _, err := segments.FindById(ctx, checkout.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById of a deleted segment err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := segments.Create(ctx, segment(checkout.Id, "beta-riders")); err != nil {
		t.Fatalf("Create after Delete: %v, want the key freed", err)
	}

	if err := segments.DeleteByProjects(ctx, []uint64{checkout.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	left, err := segments.FindPageByProject(ctx, checkout.Id, firstPage)
	if err != nil || len(left.Items) != 0 {
		t.Fatalf("after DeleteByProject = %+v, %v, want none", left, err)
	}
	others, err := segments.FindPageByProject(ctx, search.Id, firstPage)
	if err != nil || len(others.Items) != 1 {
		t.Fatalf("other project = %+v, %v, want its segment kept", others, err)
	}
}

func TestSegmentRepository_FindByAttributeText(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	segments := NewSegmentRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(projectId uint64, key string, expression string) domain.Segment {
		segment, err := segments.Create(ctx, domain.Segment{ProjectId: projectId, Key: key, Name: key, Expression: expression, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return segment
	}
	pune := create(checkout.Id, "pune-riders", `Rider.city == "Pune"`)
	create(checkout.Id, "staff", `Rider.staff == true`)
	create(search.Id, "pune-riders", `Rider.city == "Pune"`)
	deleted := create(checkout.Id, "deleted", `Rider.city == "BLR"`)
	if _, err := segments.Delete(ctx, checkout.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	codes := create(checkout.Id, "pune-codes", `Rider.cityCode == "PNQ"`)

	found, err := segments.FindByAttributeText(ctx, checkout.Id, "Rider.city", firstPage)
	if err != nil || found.NextCursor != nil || len(found.Items) != 2 || found.Items[0].Id != pune.Id || found.Items[1].Id != codes.Id {
		t.Fatalf("FindByAttributeText = %+v, %v, want segments %d and %d", found, err, pune.Id, codes.Id)
	}
	found, err = segments.FindByAttributeText(ctx, checkout.Id, "Rider.city", domain.PageRequest{Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Id != pune.Id || found.NextCursor == nil {
		t.Fatalf("first page = %+v, %v, want pune-riders and a cursor", found, err)
	}
	found, err = segments.FindByAttributeText(ctx, checkout.Id, "Rider.city", domain.PageRequest{Cursor: *found.NextCursor, Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Id != codes.Id || found.NextCursor != nil {
		t.Fatalf("second page = %+v, %v, want pune-codes and no cursor", found, err)
	}
}

func TestFlagRepository_FindBySegment(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	flags := NewFlagRepository(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, project.Id, "production")
	staging := newEnvironment(t, pool, user.Id, project.Id, "staging")
	qa := newEnvironment(t, pool, user.Id, project.Id, "qa")

	at := time.Now().UTC().Truncate(time.Microsecond)
	create := func(environmentId uint64, key string, segmentKeys ...string) domain.Flag {
		flag, err := flags.Create(ctx, domain.Flag{EnvironmentId: environmentId, Key: key, Name: key, Type: domain.STRING, Rules: []domain.FlagRule{}, SegmentKeys: segmentKeys, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create %s: %v", key, err)
		}
		return flag
	}
	first := create(production.Id, "first", "beta-riders", "staff")
	create(production.Id, "longer-key", "beta-riders-2")
	plain := create(production.Id, "plain")
	create(staging.Id, "staging", "beta-riders")
	deleted := create(production.Id, "deleted", "beta-riders")
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	archived := create(production.Id, "archived", "beta-riders")
	if _, err := flags.Archive(ctx, production.Id, []uint64{archived.Id}, user.Id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	create(qa.Id, "qa", "staff")

	if stored, err := flags.FindById(ctx, production.Id, first.Id); err != nil || !slices.Equal(stored.SegmentKeys, []string{"beta-riders", "staff"}) || stored.AttributePaths == nil || len(stored.AttributePaths) != 0 {
		t.Fatalf("FindById = %+v, %v, want both segment keys and an empty attribute list", stored, err)
	}
	if plain.SegmentKeys == nil || len(plain.SegmentKeys) != 0 {
		t.Fatalf("Create without references = %+v, want an empty list", plain.SegmentKeys)
	}

	found, err := flags.FindBySegment(ctx, []uint64{production.Id}, "beta-riders", firstPage)
	if err != nil || found.NextCursor != nil || len(found.Items) != 2 || found.Items[0].Id != first.Id || found.Items[1].Id != archived.Id {
		t.Fatalf("FindBySegment = %+v, %v, want flags %d and the archived %d", found, err, first.Id, archived.Id)
	}
	found, err = flags.FindBySegment(ctx, []uint64{production.Id, staging.Id}, "beta-riders", domain.PageRequest{Cursor: first.Id, Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Key != "staging" || found.Items[0].EnvironmentKey != staging.Key || found.NextCursor == nil {
		t.Fatalf("FindBySegment page = %+v, %v, want staging's flag with its environment key and a next cursor", found, err)
	}
	if none, err := flags.FindBySegment(ctx, []uint64{}, "beta-riders", firstPage); err != nil || len(none.Items) != 0 {
		t.Fatalf("FindBySegment without environments = %+v, %v, want none", none, err)
	}

	all := []uint64{production.Id, staging.Id, qa.Id}
	tests := []struct {
		environmentIds []uint64
		key            string
		want           []uint64
	}{
		{all, "beta-riders", []uint64{production.Id, staging.Id}},
		{all, "staff", []uint64{production.Id, qa.Id}},
		{[]uint64{staging.Id}, "staff", nil},
		{all, "beta", nil},
		{[]uint64{}, "beta-riders", nil},
	}
	for _, tt := range tests {
		using, err := flags.FindEnvironmentIdsBySegment(ctx, tt.environmentIds, tt.key)
		if err != nil || len(using) != len(tt.want) || (len(tt.want) > 0 && !slices.Equal(using, tt.want)) {
			t.Fatalf("FindEnvironmentIdsBySegment(%v, %q) = %v, %v, want %v", tt.environmentIds, tt.key, using, err, tt.want)
		}
	}
}

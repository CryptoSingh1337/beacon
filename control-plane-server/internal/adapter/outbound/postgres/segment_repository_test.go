package postgres

import (
	"context"
	"errors"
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
	locked, err := segments.LockById(ctx, checkout.Id, staff.Id)
	if err != nil || locked.Key != "staff" {
		t.Fatalf("LockById = %+v, %v", locked, err)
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
	shared, err := segments.FindByKeysForShare(ctx, checkout.Id, []string{"beta-riders", "staff"})
	if err != nil || len(shared) != 1 || shared[0].Id != staff.Id {
		t.Fatalf("FindByKeysForShare = %+v, %v, want only staff after the delete", shared, err)
	}
	if _, err := segments.LockById(ctx, checkout.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("LockById of a deleted segment err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := segments.Create(ctx, segment(checkout.Id, "beta-riders")); err != nil {
		t.Fatalf("Create after Delete: %v, want the key freed", err)
	}

	if err := segments.DeleteByProject(ctx, checkout.Id, user.Id); err != nil {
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

func TestSegmentRepository_SharedLockHoldsOffDelete(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	segments := NewSegmentRepository(pool)
	transactor := NewTransactor(pool)
	project := newProject(t, pool, user.Id, "Checkout")
	segment, err := segments.Create(ctx, domain.Segment{ProjectId: project.Id, Key: "beta-riders", Name: "Beta", Expression: `Rider.beta == true`, Version: 1, CreatedBy: user.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	shared, release := make(chan struct{}), make(chan struct{})
	reader := make(chan error, 1)
	go func() {
		reader <- transactor.WithinTx(ctx, func(ctx context.Context) error {
			if _, err := segments.FindByKeysForShare(ctx, project.Id, []string{"beta-riders"}); err != nil {
				return err
			}
			close(shared)
			<-release
			return nil
		})
	}()
	<-shared

	locked := make(chan time.Time, 1)
	writer := make(chan error, 1)
	go func() {
		writer <- transactor.WithinTx(ctx, func(ctx context.Context) error {
			if _, err := segments.LockById(ctx, project.Id, segment.Id); err != nil {
				return err
			}
			locked <- time.Now()
			return nil
		})
	}()

	time.Sleep(200 * time.Millisecond)
	released := time.Now()
	close(release)
	if err := <-reader; err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	if err := <-writer; err != nil {
		t.Fatalf("locker: %v", err)
	}
	if at := <-locked; at.Before(released) {
		t.Fatalf("LockById returned at %v, before the shared lock was released at %v", at, released)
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

func TestFlagRepository_FindBySegmentText(t *testing.T) {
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
	first := create(production.Id, "first", domain.FlagRule{Id: "r1", Expression: new("Rider.age > 20"), Value: `"a"`}, domain.FlagRule{Id: "r2", Expression: new(`in segment "beta-riders"`), Value: `"b"`})
	create(production.Id, "in-value", domain.FlagRule{Id: "r1", Value: `"\"beta-riders\""`})
	create(production.Id, "longer-key", domain.FlagRule{Id: "r1", Expression: new(`in segment "beta-riders-2"`), Value: `"a"`})
	create(staging.Id, "staging", domain.FlagRule{Id: "r1", Expression: new(`not(in segment "beta-riders")`), Value: `"a"`})
	deleted := create(production.Id, "deleted", domain.FlagRule{Id: "r1", Expression: new(`in segment "beta-riders"`), Value: `"a"`})
	if _, err := flags.Delete(ctx, production.Id, deleted.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	plan := create(production.Id, "plan", domain.FlagRule{Id: "r1", Expression: new(`Rider.plan == "beta-riders"`), Value: `"a"`})

	found, err := flags.FindBySegmentText(ctx, []uint64{production.Id}, `"beta-riders"`, firstPage)
	if err != nil || found.NextCursor != nil || len(found.Items) != 2 || found.Items[0].Id != first.Id || found.Items[1].Id != plan.Id {
		t.Fatalf("FindBySegmentText = %+v, %v, want flags %d and %d", found, err, first.Id, plan.Id)
	}
	found, err = flags.FindBySegmentText(ctx, []uint64{production.Id, staging.Id}, `"beta-riders"`, domain.PageRequest{Cursor: first.Id, Limit: 1})
	if err != nil || len(found.Items) != 1 || found.Items[0].Key != "staging" || found.NextCursor == nil {
		t.Fatalf("FindBySegmentText page = %+v, %v, want staging and a next cursor", found, err)
	}
	if none, err := flags.FindBySegmentText(ctx, []uint64{}, `"beta-riders"`, firstPage); err != nil || len(none.Items) != 0 {
		t.Fatalf("FindBySegmentText without environments = %+v, %v, want none", none, err)
	}
}

package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestContextAttributeRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	attributes := NewContextAttributeRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	at := time.Now().UTC().Truncate(time.Microsecond)
	attribute := func(projectId uint64, path string) domain.ContextAttribute {
		return domain.ContextAttribute{ProjectId: projectId, Path: path, Type: domain.AttributeString, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}

	city := attribute(checkout.Id, "Rider.city")
	city.Description, city.AllowedValues, city.Identifier = new("Where the ride starts"), []string{"BLR", "DEL"}, true
	created, err := attributes.Create(ctx, city)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || created.Path != "Rider.city" || *created.Description != "Where the ride starts" || !slices.Equal(created.AllowedValues, []string{"BLR", "DEL"}) ||
		!created.Identifier || created.Version != 1 || !created.CreatedAt.Equal(at) {
		t.Fatalf("created = %+v", created)
	}
	age, err := attributes.Create(ctx, attribute(checkout.Id, "Rider.age"))
	if err != nil || age.AllowedValues != nil || age.Description != nil {
		t.Fatalf("Create without allowed values = %+v, %v, want null allowed values", age, err)
	}

	if _, err := attributes.Create(ctx, attribute(checkout.Id, "Rider.city")); !errors.Is(err, domain.ErrAttributePathTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrAttributePathTaken)
	}
	if _, err := attributes.Create(ctx, attribute(checkout.Id, "rider.city")); err != nil {
		t.Fatalf("Create in another case: %v", err)
	}
	if _, err := attributes.Create(ctx, attribute(search.Id, "Rider.city")); err != nil {
		t.Fatalf("Create in another project: %v", err)
	}

	all, err := attributes.FindByProject(ctx, checkout.Id)
	if err != nil || len(all) != 3 || all[0].Path != "Rider.age" || all[1].Path != "Rider.city" {
		t.Fatalf("FindByProject = %+v, %v, want checkout's three attributes by path", all, err)
	}
	if _, err := attributes.FindById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if byPath, err := attributes.FindByPath(ctx, checkout.Id, "Rider.city"); err != nil || byPath.Id != created.Id {
		t.Fatalf("FindByPath = %+v, %v, want attribute %d", byPath, err, created.Id)
	}
	if _, err := attributes.FindByPath(ctx, checkout.Id, "Rider.City"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByPath in another case err = %v, want %v", err, domain.ErrNotFound)
	}

	created.Type, created.Description, created.AllowedValues, created.Identifier, created.UpdatedBy = domain.AttributeStringList, nil, nil, false, &user.Id
	updated, err := attributes.Update(ctx, created)
	if err != nil || updated.Type != domain.AttributeStringList || updated.Description != nil || updated.AllowedValues != nil || updated.Identifier ||
		updated.Version != 2 || updated.Path != "Rider.city" || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new fields at version 2", updated, err)
	}
	if _, err := attributes.Update(ctx, created); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update with the stale version 1 err = %v, want %v", err, domain.ErrNotFound)
	}

	if _, err := attributes.Delete(ctx, search.Id, created.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete from another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := attributes.Delete(ctx, checkout.Id, created.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := attributes.FindById(ctx, checkout.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := attributes.Create(ctx, attribute(checkout.Id, "Rider.city")); err != nil {
		t.Fatalf("Create after Delete: %v, want the path freed", err)
	}

	if err := attributes.DeleteByProjects(ctx, []uint64{checkout.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if left, err := attributes.FindByProject(ctx, checkout.Id); err != nil || len(left) != 0 {
		t.Fatalf("FindByProject after DeleteByProject = %+v, %v, want none", left, err)
	}
	if left, err := attributes.FindByProject(ctx, search.Id); err != nil || len(left) != 1 {
		t.Fatalf("other project's attributes = %+v, %v, want one kept", left, err)
	}
}

func TestContextAttributeRepository_CreateMany(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	attributes := NewContextAttributeRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	at := time.Now().UTC().Truncate(time.Microsecond)
	attribute := func(path string, attributeType domain.ContextAttributeType) domain.ContextAttribute {
		return domain.ContextAttribute{ProjectId: checkout.Id, Path: path, Type: attributeType, Version: 1, CreatedBy: user.Id, CreatedAt: at}
	}

	created, err := attributes.CreateMany(ctx, []domain.ContextAttribute{
		attribute("Rider.age", domain.AttributeNumber), attribute("Rider.city", domain.AttributeString), attribute("Rider.tags", domain.AttributeStringList),
	})
	if err != nil || len(created) != 3 || created[0].Path != "Rider.age" || created[1].Type != domain.AttributeString || created[2].Path != "Rider.tags" ||
		created[0].Id == 0 || created[0].Id >= created[2].Id || created[1].AllowedValues != nil || !created[2].CreatedAt.Equal(at) {
		t.Fatalf("CreateMany = %+v, %v, want three attributes in order", created, err)
	}
	if _, err := attributes.CreateMany(ctx, []domain.ContextAttribute{attribute("Rider.plan", domain.AttributeString), attribute("Rider.city", domain.AttributeString)}); !errors.Is(err, domain.ErrAttributePathTaken) {
		t.Fatalf("CreateMany with a taken path err = %v, want %v", err, domain.ErrAttributePathTaken)
	}
	if none, err := attributes.CreateMany(ctx, nil); err != nil || len(none) != 0 {
		t.Fatalf("CreateMany of none = %+v, %v, want none", none, err)
	}
	if declared, err := attributes.FindByProject(ctx, checkout.Id); err != nil || len(declared) != 3 {
		t.Fatalf("FindByProject = %+v, %v, want the three, nothing from the refused insert", declared, err)
	}
}

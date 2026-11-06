package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestEnvironmentRepository_Update(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	environments := NewEnvironmentRepository(pool)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "checkout")
	search := newProject(t, pool, alice.Id, "search")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	if production.Version != 1 {
		t.Fatalf("created = %+v, want version 1", production)
	}

	found, err := environments.FindById(ctx, checkout.Id, production.Id)
	if err != nil || found.Id != production.Id || found.Version != 1 {
		t.Fatalf("FindById = %+v, %v, want production at version 1", found, err)
	}
	if _, err := environments.FindById(ctx, search.Id, production.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another project err = %v, want %v", err, domain.ErrNotFound)
	}

	updated, err := environments.Update(ctx, domain.Environment{Id: production.Id, ProjectId: checkout.Id, Name: "Live", Description: new("Customers"), Version: 1, UpdatedBy: &bob.Id})
	if err != nil || updated.Name != "Live" || *updated.Description != "Customers" || updated.Key != "production" || updated.Version != 2 || *updated.UpdatedBy != bob.Id {
		t.Fatalf("Update = %+v, %v, want the new name and description at version 2", updated, err)
	}
	if _, err := environments.Update(ctx, domain.Environment{Id: production.Id, ProjectId: checkout.Id, Name: "Stale", Version: 1, UpdatedBy: &bob.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update at a stale version err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := environments.Update(ctx, domain.Environment{Id: production.Id, ProjectId: search.Id, Name: "Moved", Version: 2, UpdatedBy: &bob.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if stored, err := environments.FindById(ctx, checkout.Id, production.Id); err != nil || stored.Name != "Live" || stored.Version != 2 {
		t.Fatalf("stored = %+v, %v, want Live at version 2", stored, err)
	}
}

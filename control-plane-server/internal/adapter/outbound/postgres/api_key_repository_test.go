package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func actionId(t *testing.T, pool *pgxpool.Pool, name string) uint64 {
	t.Helper()
	actions, err := NewActionRepository(pool).FindAll(context.Background())
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	for _, action := range actions {
		if action.Name == name {
			return action.Id
		}
	}
	t.Fatalf("no action %s", name)
	return 0
}

func TestApiKeyRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	apiKeys := NewApiKeyRepository(pool)
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	create := func(projectId uint64, name string, keyHash string, expiresAt *time.Time) domain.ApiKey {
		t.Helper()
		apiKey, err := apiKeys.Create(ctx, domain.ApiKey{
			Name:      name,
			KeyHash:   keyHash,
			KeyPrefix: "bcn_" + keyHash[:4],
			ProjectId: projectId,
			ExpiresAt: expiresAt,
			CreatedBy: alice.Id,
			CreatedAt: time.Now().UTC(),
		})
		if err != nil {
			t.Fatalf("Create %s: %v", name, err)
		}
		return apiKey
	}
	addScope := func(apiKeyId uint64, action string) error {
		_, err := apiKeys.AddScope(ctx, domain.ApiKeyScope{ApiKeyId: apiKeyId, ActionId: actionId(t, pool, action), CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
		return err
	}

	ci := create(checkout.Id, "ci", "hashci01", &expiresAt)
	if ci.Id == 0 || ci.KeyHash != "hashci01" || ci.KeyPrefix != "bcn_hash" || ci.IsDeleted || !ci.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Create = %+v", ci)
	}
	for _, action := range []string{domain.ProjectRead, domain.EnvironmentCreate} {
		if err := addScope(ci.Id, action); err != nil {
			t.Fatalf("AddScope %s: %v", action, err)
		}
	}
	if err := addScope(ci.Id, domain.ProjectRead); err == nil {
		t.Fatalf("duplicate AddScope succeeded, want the unique index to reject it")
	}
	sdk := create(checkout.Id, "sdk", "hashsdk1", nil)
	create(search.Id, "search", "hashsrch", nil)

	found, err := apiKeys.FindById(ctx, checkout.Id, ci.Id)
	if err != nil {
		t.Fatalf("FindById: %v", err)
	}
	wantScopes := []domain.Scope{
		{ActionId: actionId(t, pool, domain.EnvironmentCreate), Action: domain.EnvironmentCreate},
		{ActionId: actionId(t, pool, domain.ProjectRead), Action: domain.ProjectRead},
	}
	if found.Name != "ci" || found.ProjectId != checkout.Id || found.KeyPrefix != "bcn_hash" || found.CreatedBy != "Alice" ||
		found.LastUsedAt != nil || !found.ExpiresAt.Equal(expiresAt) || found.CreatedAt.IsZero() || !slices.Equal(found.Scopes, wantScopes) {
		t.Fatalf("FindById = %+v, want ci by Alice with scopes %v", found, wantScopes)
	}
	if _, err := apiKeys.FindById(ctx, search.Id, ci.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	listed, err := items(apiKeys.FindByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(listed) != 2 || listed[0].Id != ci.Id || listed[1].Id != sdk.Id {
		t.Fatalf("FindByProject = %+v, %v, want ci and sdk", listed, err)
	}
	if listed[1].Scopes == nil || len(listed[1].Scopes) != 0 || listed[1].ExpiresAt != nil {
		t.Fatalf("sdk = %+v, want no scopes and no expiry", listed[1])
	}

	if _, err := apiKeys.Delete(ctx, search.Id, ci.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete in another project err = %v, want %v", err, domain.ErrNotFound)
	}
	deleted, err := apiKeys.Delete(ctx, checkout.Id, ci.Id, alice.Id)
	if err != nil || !deleted.IsDeleted || *deleted.UpdatedBy != alice.Id || deleted.UpdatedAt == nil {
		t.Fatalf("Delete = %+v, %v, want is_deleted, updated_by and updated_at set", deleted, err)
	}
	if _, err := apiKeys.Delete(ctx, checkout.Id, ci.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := apiKeys.FindById(ctx, checkout.Id, ci.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := apiKeys.DeleteByProject(ctx, checkout.Id, alice.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if listed, err := items(apiKeys.FindByProject(ctx, checkout.Id, firstPage)); err != nil || len(listed) != 0 {
		t.Fatalf("FindByProject after DeleteByProject = %+v, %v, want none", listed, err)
	}
	if listed, err := items(apiKeys.FindByProject(ctx, search.Id, firstPage)); err != nil || len(listed) != 1 {
		t.Fatalf("FindByProject of another project = %+v, %v, want its key kept", listed, err)
	}
}

package postgres

import (
	"context"
	"errors"
	"reflect"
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
	addScopes := func(apiKeyId uint64, actions ...string) error {
		ids := []uint64{}
		for _, action := range actions {
			ids = append(ids, actionId(t, pool, action))
		}
		return apiKeys.AddScopes(ctx, apiKeyId, ids, alice.Id, time.Now().UTC())
	}

	ci := create(checkout.Id, "ci", "hashci01", &expiresAt)
	if ci.Id == 0 || ci.KeyHash != "hashci01" || ci.KeyPrefix != "bcn_hash" || ci.IsDeleted || !ci.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("Create = %+v", ci)
	}
	if err := addScopes(ci.Id, domain.ProjectRead, domain.EnvironmentCreate); err != nil {
		t.Fatalf("AddScopes: %v", err)
	}
	if err := addScopes(ci.Id, domain.ProjectRead); err == nil {
		t.Fatalf("duplicate AddScopes succeeded, want the unique index to reject it")
	}
	if err := addScopes(ci.Id); err != nil {
		t.Fatalf("AddScopes without actions: %v", err)
	}
	var scopes int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM api_key_scopes WHERE api_key_id = $1 AND created_by = $2`, ci.Id, alice.Id).Scan(&scopes); err != nil || scopes != 2 {
		t.Fatalf("scopes = %d, %v, want the two from one insert", scopes, err)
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

	if err := apiKeys.DeleteByProjects(ctx, []uint64{checkout.Id}, alice.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if listed, err := items(apiKeys.FindByProject(ctx, checkout.Id, firstPage)); err != nil || len(listed) != 0 {
		t.Fatalf("FindByProject after DeleteByProject = %+v, %v, want none", listed, err)
	}
	if listed, err := items(apiKeys.FindByProject(ctx, search.Id, firstPage)); err != nil || len(listed) != 1 {
		t.Fatalf("FindByProject of another project = %+v, %v, want its key kept", listed, err)
	}
}

func TestApiKeyRepository_FindByHashAndMarkUsed(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	apiKeys := NewApiKeyRepository(pool)
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	created, err := apiKeys.Create(ctx, domain.ApiKey{Name: "ci", KeyHash: "hashci01", KeyPrefix: "bcn_hash", ProjectId: checkout.Id, ExpiresAt: &expiresAt, CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := apiKeys.AddScopes(ctx, created.Id, []uint64{actionId(t, pool, domain.ProjectRead), actionId(t, pool, domain.EnvironmentRead)}, alice.Id, time.Now().UTC()); err != nil {
		t.Fatalf("AddScopes: %v", err)
	}

	want := domain.AuthenticatedApiKey{Id: created.Id, Name: "ci", ProjectId: checkout.Id, ProjectKey: checkout.Key, Scopes: []string{domain.EnvironmentRead, domain.ProjectRead}, CreatedBy: alice.Id, ExpiresAt: &expiresAt}
	found, err := apiKeys.FindByHash(ctx, "hashci01")
	if err != nil || found.ExpiresAt == nil || !found.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("FindByHash = %+v, %v, want it expiring at %v", found, err, expiresAt)
	}
	found.ExpiresAt = want.ExpiresAt
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("FindByHash = %+v, want %+v", found, want)
	}
	if _, err := apiKeys.FindByHash(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByHash of an unknown hash err = %v, want %v", err, domain.ErrNotFound)
	}

	usedAt := time.Now().UTC().Truncate(time.Microsecond)
	uses := []struct {
		name   string
		usedAt time.Time
		want   time.Time
	}{
		{"first use", usedAt, usedAt},
		{"30 seconds later", usedAt.Add(30 * time.Second), usedAt},
		{"a minute later", usedAt.Add(time.Minute), usedAt.Add(time.Minute)},
	}
	for _, use := range uses {
		if err := apiKeys.MarkUsed(ctx, created.Id, use.usedAt, use.usedAt.Add(-time.Minute)); err != nil {
			t.Fatalf("MarkUsed %s: %v", use.name, err)
		}
		found, err := apiKeys.FindByHash(ctx, "hashci01")
		if err != nil || found.LastUsedAt == nil || !found.LastUsedAt.Equal(use.want) {
			t.Fatalf("last_used_at after %s = %v, %v, want %v", use.name, found.LastUsedAt, err, use.want)
		}
	}
	var updatedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT updated_at FROM api_keys WHERE id = $1`, created.Id).Scan(&updatedAt); err != nil || updatedAt != nil {
		t.Fatalf("updated_at = %v, %v, want it untouched by use", updatedAt, err)
	}

	if _, err := apiKeys.Delete(ctx, checkout.Id, created.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if found, err := apiKeys.FindByHash(ctx, "hashci01"); err != nil || !found.IsDeleted {
		t.Fatalf("FindByHash of a revoked key = %+v, %v, want it found as deleted", found, err)
	}
}

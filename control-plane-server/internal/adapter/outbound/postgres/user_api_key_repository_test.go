package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestUserApiKeyRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	apiKeys := NewUserApiKeyRepository(pool)
	create := func(userId uint64, hash string, expiresAt *time.Time) domain.UserApiKey {
		t.Helper()
		key, err := apiKeys.Create(ctx, domain.UserApiKey{
			UserId: userId, Name: "ci", KeyHash: hash, KeyPrefix: "bcn_u_abcd", ExpiresAt: expiresAt, CreatedAt: time.Now().UTC(),
		})
		if err != nil {
			t.Fatal(err)
		}
		return key
	}

	if keys, err := items(apiKeys.FindByUser(ctx, alice.Id, firstPage)); err != nil || keys == nil || len(keys) != 0 {
		t.Fatalf("empty list = %+v, %v", keys, err)
	}
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	first := create(alice.Id, "first-hash", &expiresAt)
	if first.Id == 0 || first.KeyHash != "first-hash" || first.KeyPrefix != "bcn_u_abcd" || first.UserId != alice.Id ||
		first.IsDeleted || first.LastUsedAt != nil || !first.ExpiresAt.Equal(expiresAt) || first.CreatedAt.IsZero() || first.UpdatedAt != nil {
		t.Fatalf("Create = %+v", first)
	}
	past := time.Now().UTC().Add(-time.Hour)
	expired := create(alice.Id, "expired-hash", &past)
	noExpiry := create(alice.Id, "no-expiry-hash", nil)
	bobKey := create(bob.Id, "bob-hash", nil)
	if keys, err := items(apiKeys.FindByUser(ctx, alice.Id, firstPage)); err != nil || len(keys) != 3 ||
		keys[0].Id != first.Id || keys[1].Id != expired.Id || keys[2].Id != noExpiry.Id || keys[2].ExpiresAt != nil {
		t.Fatalf("FindByUser = %+v, %v; want only Alice's keys, including expired", keys, err)
	}
	if _, err := apiKeys.Create(ctx, domain.UserApiKey{UserId: bob.Id, Name: "duplicate", KeyHash: first.KeyHash, KeyPrefix: first.KeyPrefix, CreatedAt: time.Now()}); err == nil {
		t.Fatal("duplicate key hash succeeded")
	}
	if _, err := apiKeys.Delete(ctx, bob.Id, first.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoke another user's key: %v", err)
	}
	revoked, err := apiKeys.Delete(ctx, alice.Id, first.Id)
	if err != nil || !revoked.IsDeleted || revoked.UpdatedAt == nil {
		t.Fatalf("Delete = %+v, %v", revoked, err)
	}
	for _, id := range []uint64{first.Id, bobKey.Id, 999} {
		if _, err := apiKeys.Delete(ctx, alice.Id, id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("revoke %d: %v, want not found", id, err)
		}
	}
	if keys, err := items(apiKeys.FindByUser(ctx, alice.Id, firstPage)); err != nil || len(keys) != 2 || keys[0].Id != expired.Id {
		t.Fatalf("list after revoke = %+v, %v", keys, err)
	}
	if keys, err := items(apiKeys.FindByUser(ctx, bob.Id, firstPage)); err != nil || len(keys) != 1 || keys[0].Id != bobKey.Id {
		t.Fatalf("Bob's keys = %+v, %v", keys, err)
	}

	if err := apiKeys.DeleteByUser(ctx, alice.Id); err != nil {
		t.Fatalf("DeleteByUser: %v", err)
	}
	if keys, err := items(apiKeys.FindByUser(ctx, alice.Id, firstPage)); err != nil || len(keys) != 0 {
		t.Fatalf("Alice's keys after DeleteByUser = %+v, %v, want none", keys, err)
	}
	if keys, err := items(apiKeys.FindByUser(ctx, bob.Id, firstPage)); err != nil || len(keys) != 1 {
		t.Fatalf("Bob's keys after DeleteByUser = %+v, %v, want his key kept", keys, err)
	}
}

func TestUserApiKeyRepository_FindByHashAndMarkUsed(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	apiKeys := NewUserApiKeyRepository(pool)
	created, err := apiKeys.Create(ctx, domain.UserApiKey{UserId: alice.Id, Name: "ci", KeyHash: "alice-hash", KeyPrefix: "bcn_u_abcd", CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if found, err := apiKeys.FindByHash(ctx, "alice-hash"); err != nil || found.Id != created.Id || found.UserId != alice.Id || found.IsDeleted {
		t.Fatalf("FindByHash = %+v, %v, want Alice's key", found, err)
	}
	if _, err := apiKeys.FindByHash(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByHash of an unknown hash err = %v, want %v", err, domain.ErrNotFound)
	}

	usedAt := time.Now().UTC().Truncate(time.Microsecond)
	for _, use := range []struct {
		usedAt time.Time
		want   time.Time
	}{{usedAt, usedAt}, {usedAt.Add(30 * time.Second), usedAt}, {usedAt.Add(time.Minute), usedAt.Add(time.Minute)}} {
		if err := apiKeys.MarkUsed(ctx, created.Id, use.usedAt, use.usedAt.Add(-time.Minute)); err != nil {
			t.Fatalf("MarkUsed: %v", err)
		}
		found, err := apiKeys.FindByHash(ctx, "alice-hash")
		if err != nil || found.LastUsedAt == nil || !found.LastUsedAt.Equal(use.want) || found.UpdatedAt != nil {
			t.Fatalf("after a use at %v: %+v, %v, want last_used_at %v and no updated_at", use.usedAt, found, err, use.want)
		}
	}

	if _, err := apiKeys.Delete(ctx, alice.Id, created.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if found, err := apiKeys.FindByHash(ctx, "alice-hash"); err != nil || !found.IsDeleted {
		t.Fatalf("FindByHash of a revoked key = %+v, %v, want it found as deleted", found, err)
	}
}

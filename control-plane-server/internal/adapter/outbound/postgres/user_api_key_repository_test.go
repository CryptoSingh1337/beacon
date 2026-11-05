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

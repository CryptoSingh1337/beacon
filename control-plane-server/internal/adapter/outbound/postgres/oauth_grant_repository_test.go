package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestOAuthGrantRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	client := createOAuthClient(t, NewOAuthClientRepository(pool), "k3VqzBxr7y2MabcdEfgHiw")
	grants := NewOAuthGrantRepository(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	create := func(userId uint64, prefix string, refreshExpiresAt time.Time) domain.OAuthGrant {
		t.Helper()
		grant, err := grants.Create(ctx, domain.OAuthGrant{UserId: userId, OAuthClientId: client.Id, RedirectUri: "https://claude.ai/api/mcp/auth_callback",
			AccessTokenHash: prefix + "-access", AccessTokenExpiresAt: now.Add(time.Hour),
			RefreshTokenHash: prefix + "-refresh", RefreshTokenExpiresAt: refreshExpiresAt, CreatedAt: now})
		if err != nil {
			t.Fatalf("Create grant: %v", err)
		}
		return grant
	}

	first := create(alice.Id, "first", now.Add(30*24*time.Hour))
	if first.Id == 0 || first.IsDeleted || first.LastUsedAt != nil || first.UpdatedAt != nil || !first.AccessTokenExpiresAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("Create = %+v", first)
	}
	lapsed := create(alice.Id, "lapsed", now.Add(-time.Minute))
	revoked := create(alice.Id, "revoked", now.Add(time.Hour))
	bobGrant := create(bob.Id, "bob", now.Add(time.Hour))
	if _, err := grants.Delete(ctx, alice.Id, revoked.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	listed, err := items(grants.FindByUser(ctx, alice.Id, now, firstPage))
	if err != nil || len(listed) != 1 || listed[0].Id != first.Id || listed[0].ClientKey != client.Key || listed[0].ClientName != "Claude" {
		t.Fatalf("FindByUser = %+v, %v; want only Alice's live grant, with its client", listed, err)
	}
	if found, err := grants.FindByAccessTokenHash(ctx, "revoked-access"); err != nil || found.Id != revoked.Id || !found.IsDeleted {
		t.Fatalf("FindByAccessTokenHash of a revoked grant = %+v, %v; want it found as deleted", found, err)
	}
	if found, err := grants.FindByAccessTokenHash(ctx, "first-access"); err != nil || found.Id != first.Id || found.ClientKey != client.Key || found.ClientName != "Claude" {
		t.Fatalf("FindByAccessTokenHash = %+v, %v; want the grant with its client", found, err)
	}
	if found, err := grants.FindByRefreshTokenHash(ctx, "lapsed-refresh"); err != nil || found.Id != lapsed.Id {
		t.Fatalf("FindByRefreshTokenHash = %+v, %v", found, err)
	}
	if _, err := grants.FindByAccessTokenHash(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByAccessTokenHash of an unknown hash err = %v, want not found", err)
	}

	rotated := first
	rotated.AccessTokenHash, rotated.RefreshTokenHash = "second-access", "second-refresh"
	rotated.AccessTokenExpiresAt, rotated.RefreshTokenExpiresAt = now.Add(2*time.Hour), now.Add(31*24*time.Hour)
	got, err := grants.Rotate(ctx, rotated, "first-refresh", now)
	if err != nil || got.AccessTokenHash != "second-access" || got.RefreshTokenHash != "second-refresh" ||
		!got.RefreshTokenExpiresAt.Equal(now.Add(31*24*time.Hour)) || got.UpdatedAt == nil {
		t.Fatalf("Rotate = %+v, %v; want the new tokens", got, err)
	}
	stale := rotated
	stale.AccessTokenHash, stale.RefreshTokenHash = "third-access", "third-refresh"
	if _, err := grants.Rotate(ctx, stale, "first-refresh", now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Rotate from a rotated token err = %v, want not found", err)
	}
	revokedRotation := revoked
	revokedRotation.AccessTokenHash, revokedRotation.RefreshTokenHash = "fourth-access", "fourth-refresh"
	if _, err := grants.Rotate(ctx, revokedRotation, "revoked-refresh", now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Rotate of a revoked grant err = %v, want not found", err)
	}
	if _, err := grants.FindByAccessTokenHash(ctx, "first-access"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("old access token err = %v, want not found", err)
	}

	if _, err := grants.Delete(ctx, bob.Id, first.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoke another user's grant err = %v, want not found", err)
	}
	if _, err := grants.Delete(ctx, alice.Id, revoked.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoke a revoked grant err = %v, want not found", err)
	}
	if err := grants.DeleteByUser(ctx, alice.Id); err != nil {
		t.Fatalf("DeleteByUser: %v", err)
	}
	if listed, err := items(grants.FindByUser(ctx, alice.Id, now, firstPage)); err != nil || len(listed) != 0 {
		t.Fatalf("Alice's grants after DeleteByUser = %+v, %v; want none", listed, err)
	}
	if listed, err := items(grants.FindByUser(ctx, bob.Id, now, firstPage)); err != nil || len(listed) != 1 || listed[0].Id != bobGrant.Id {
		t.Fatalf("Bob's grants after DeleteByUser = %+v, %v; want his grant kept", listed, err)
	}
}

func TestOAuthGrantRepository_RevokeByUsedRefreshToken(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	clients := NewOAuthClientRepository(pool)
	client := createOAuthClient(t, clients, "k3VqzBxr7y2MabcdEfgHiw")
	other := createOAuthClient(t, clients, "p8WnLcYt4u6QhijkLmnOpq")
	grants := NewOAuthGrantRepository(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	grant, err := grants.Create(ctx, domain.OAuthGrant{UserId: alice.Id, OAuthClientId: client.Id, RedirectUri: "https://claude.ai/cb",
		AccessTokenHash: "first-access", AccessTokenExpiresAt: now.Add(time.Hour), RefreshTokenHash: "first-refresh",
		RefreshTokenExpiresAt: now.Add(time.Hour), CreatedAt: now})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	rotate := func(from string, to string) {
		t.Helper()
		next := grant
		next.AccessTokenHash, next.RefreshTokenHash = to+"-access", to+"-refresh"
		if _, err := grants.Rotate(ctx, next, from+"-refresh", now); err != nil {
			t.Fatalf("Rotate from %s: %v", from, err)
		}
	}
	rotate("first", "second")
	rotate("second", "third")

	for _, refused := range []struct {
		name       string
		hash       string
		clientId   uint64
		usedBefore time.Time
	}{
		{"within the grace", "first-refresh", client.Id, now.Add(-time.Microsecond)},
		{"another client", "first-refresh", other.Id, now},
		{"unknown token", "missing-refresh", client.Id, now},
		{"current token", "third-refresh", client.Id, now},
	} {
		if _, err := grants.RevokeByUsedRefreshToken(ctx, refused.hash, refused.clientId, refused.usedBefore); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("RevokeByUsedRefreshToken %s err = %v, want not found", refused.name, err)
		}
	}
	if found, err := grants.FindByAccessTokenHash(ctx, "third-access"); err != nil || found.IsDeleted {
		t.Fatalf("grant after refused revocations = %+v, %v; want it live", found, err)
	}

	revoked, err := grants.RevokeByUsedRefreshToken(ctx, "first-refresh", client.Id, now)
	if err != nil || revoked.Id != grant.Id || !revoked.IsDeleted {
		t.Fatalf("RevokeByUsedRefreshToken = %+v, %v; want the grant revoked", revoked, err)
	}
	if found, err := grants.FindByAccessTokenHash(ctx, "third-access"); err != nil || !found.IsDeleted {
		t.Fatalf("grant after revocation = %+v, %v; want it deleted", found, err)
	}
	if _, err := grants.RevokeByUsedRefreshToken(ctx, "second-refresh", client.Id, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RevokeByUsedRefreshToken of a revoked grant err = %v, want not found", err)
	}
}

func TestOAuthGrantRepository_MarkUsed(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	client := createOAuthClient(t, NewOAuthClientRepository(pool), "k3VqzBxr7y2MabcdEfgHiw")
	grants := NewOAuthGrantRepository(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	grant, err := grants.Create(ctx, domain.OAuthGrant{UserId: alice.Id, OAuthClientId: client.Id, RedirectUri: "https://claude.ai/cb",
		AccessTokenHash: "access", AccessTokenExpiresAt: now.Add(time.Hour), RefreshTokenHash: "refresh",
		RefreshTokenExpiresAt: now.Add(time.Hour), CreatedAt: now})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, use := range []struct {
		usedAt time.Time
		want   time.Time
	}{{now, now}, {now.Add(30 * time.Second), now}, {now.Add(time.Minute), now.Add(time.Minute)}} {
		if err := grants.MarkUsed(ctx, grant.Id, use.usedAt, use.usedAt.Add(-time.Minute)); err != nil {
			t.Fatalf("MarkUsed: %v", err)
		}
		found, err := grants.FindByAccessTokenHash(ctx, "access")
		if err != nil || found.LastUsedAt == nil || !found.LastUsedAt.Equal(use.want) || found.UpdatedAt != nil {
			t.Fatalf("after a use at %v: %+v, %v; want last_used_at %v and no updated_at", use.usedAt, found, err, use.want)
		}
	}
}

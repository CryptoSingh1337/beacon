package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func createOAuthClient(t *testing.T, clients *OAuthClientRepository, key string) domain.OAuthClient {
	t.Helper()
	client, err := clients.Create(context.Background(), domain.OAuthClient{
		Key: key, Name: "Claude", RedirectUris: []string{"https://claude.ai/api/mcp/auth_callback", "http://localhost:33418/callback"},
		TokenEndpointAuthMethod: domain.OAuthAuthNone, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Create client: %v", err)
	}
	return client
}

func TestOAuthClientRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	clients := NewOAuthClientRepository(pool)

	public := createOAuthClient(t, clients, "k3VqzBxr7y2MabcdEfgHiw")
	if public.Id == 0 || public.Key != "k3VqzBxr7y2MabcdEfgHiw" || public.SecretHash != nil || public.CreatedAt.IsZero() ||
		!slices.Equal(public.RedirectUris, []string{"https://claude.ai/api/mcp/auth_callback", "http://localhost:33418/callback"}) {
		t.Fatalf("Create = %+v, want the client with its redirect URIs in order", public)
	}
	secretHash := "secret-hash"
	confidential, err := clients.Create(ctx, domain.OAuthClient{Key: "x7Qm3kV2T0ab9LwZp4R1sA", Name: "ChatGPT",
		RedirectUris: []string{"https://chatgpt.com/cb"}, TokenEndpointAuthMethod: domain.OAuthAuthClientSecretBasic,
		SecretHash: &secretHash, CreatedAt: time.Now().UTC()})
	if err != nil || confidential.SecretHash == nil || *confidential.SecretHash != secretHash || confidential.TokenEndpointAuthMethod != "client_secret_basic" {
		t.Fatalf("Create confidential = %+v, %v", confidential, err)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT redirect_uris::text FROM oauth_clients WHERE id = $1`, confidential.Id).Scan(&stored); err != nil ||
		stored != `["https://chatgpt.com/cb"]` {
		t.Fatalf("stored redirect_uris = %s, %v; want a JSON array", stored, err)
	}

	if found, err := clients.FindByKey(ctx, public.Key); err != nil || found.Id != public.Id || found.Name != "Claude" || len(found.RedirectUris) != 2 {
		t.Fatalf("FindByKey = %+v, %v", found, err)
	}
	if _, err := clients.FindByKey(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByKey of an unknown key err = %v, want not found", err)
	}
	if _, err := clients.Create(ctx, domain.OAuthClient{Key: public.Key, Name: "Copy", RedirectUris: []string{"https://a.example"},
		TokenEndpointAuthMethod: domain.OAuthAuthNone, CreatedAt: time.Now().UTC()}); err == nil {
		t.Fatal("a repeated client_id succeeded")
	}
}

func TestOAuthCodeRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	client := createOAuthClient(t, NewOAuthClientRepository(pool), "k3VqzBxr7y2MabcdEfgHiw")
	codes := NewOAuthCodeRepository(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	create := func(hash string, expiresAt time.Time) domain.OAuthCode {
		t.Helper()
		code, err := codes.Create(ctx, domain.OAuthCode{CodeHash: hash, OAuthClientId: client.Id, UserId: alice.Id,
			RedirectUri: "https://claude.ai/api/mcp/auth_callback", CodeChallenge: "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
			ExpiresAt: expiresAt, CreatedAt: now})
		if err != nil {
			t.Fatalf("Create code: %v", err)
		}
		return code
	}

	live := create("live-hash", now.Add(5*time.Minute))
	if live.Id == 0 || live.UsedAt != nil || live.UserId != alice.Id || live.OAuthClientId != client.Id || !live.ExpiresAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("Create = %+v", live)
	}
	used, err := codes.Use(ctx, "live-hash", now)
	if err != nil || used.Id != live.Id || used.UsedAt == nil || !used.UsedAt.Equal(now) || used.CodeChallenge != live.CodeChallenge {
		t.Fatalf("Use = %+v, %v; want the code marked used", used, err)
	}
	if _, err := codes.Use(ctx, "live-hash", now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Use err = %v, want not found", err)
	}
	create("expired-hash", now.Add(time.Minute))
	if _, err := codes.Use(ctx, "expired-hash", now.Add(time.Minute)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Use at expiry err = %v, want not found", err)
	}
	if _, err := codes.Use(ctx, "missing", now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Use of an unknown code err = %v, want not found", err)
	}
}

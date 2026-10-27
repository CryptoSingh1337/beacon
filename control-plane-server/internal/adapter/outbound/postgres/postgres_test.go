package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("BEACON_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BEACON_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, PoolConfig{Url: url})
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `
		TRUNCATE user_identities, user_metadata, environments, flags, invitations, api_keys, api_key_scopes,
			user_api_keys, project_members, member_roles, organization_members, organization_invitations RESTART IDENTITY;
		DELETE FROM role_policies
		WHERE role_id IN (SELECT id FROM roles WHERE project_id IS NOT NULL)
			OR policy_id IN (SELECT id FROM policies WHERE project_id IS NOT NULL);
		DELETE FROM roles WHERE project_id IS NOT NULL;
		DELETE FROM policies WHERE project_id IS NOT NULL;
		DELETE FROM projects;
		DELETE FROM organizations;
		DELETE FROM users;
		ALTER TABLE projects ALTER COLUMN id RESTART;
		ALTER TABLE organizations ALTER COLUMN id RESTART;
		ALTER TABLE users ALTER COLUMN id RESTART;`); err != nil {
		t.Fatalf("resetting: %v", err)
	}
	return pool
}

func newUser(email string) domain.User {
	return domain.User{Name: "Alice", Email: email, Password: new("hash"), CreatedAt: time.Now().UTC()}
}

func TestUserRepository(t *testing.T) {
	ctx := context.Background()
	users := NewUserRepository(newTestPool(t))

	created, err := users.Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || created.Password == nil || *created.Password != "hash" || created.Version != 1 {
		t.Fatalf("created = %+v", created)
	}

	found, err := users.FindByEmail(ctx, "ALICE@example.com")
	if err != nil || found.Id != created.Id {
		t.Fatalf("FindByEmail = %+v, %v, want user %d", found, err, created.Id)
	}

	if _, err := users.Create(ctx, newUser("Alice@Example.com")); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrEmailTaken)
	}

	verifiedAt := time.Now().UTC()
	found.Password = new("ignored")
	found.EmailVerifiedAt = &verifiedAt
	found.Version = 7
	updated, err := users.Update(ctx, found)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if *updated.Password != "hash" || updated.EmailVerifiedAt == nil || updated.Version != 1 {
		t.Fatalf("updated = %+v, want a verified email with the password and version unchanged", updated)
	}

	updated.Password = nil
	updated.PasswordChangedAt = &verifiedAt
	changed, err := users.UpdatePassword(ctx, updated)
	if err != nil {
		t.Fatalf("UpdatePassword: %v", err)
	}
	if changed.Password != nil || changed.PasswordChangedAt == nil || changed.Version != 2 {
		t.Fatalf("changed = %+v, want no password and version 2", changed)
	}
	if _, err := users.UpdatePassword(ctx, updated); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpdatePassword with the stale version 1 err = %v, want %v", err, domain.ErrNotFound)
	}

	revoked, err := users.IncrementVersion(ctx, changed.Id)
	if err != nil {
		t.Fatalf("IncrementVersion: %v", err)
	}
	if revoked.Version != 3 || revoked.Password != nil || revoked.UpdatedAt == nil {
		t.Fatalf("revoked = %+v, want version 3, the password unchanged and updated_at set", revoked)
	}
	if _, err := users.IncrementVersion(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("IncrementVersion missing err = %v, want %v", err, domain.ErrNotFound)
	}

	if _, err := users.FindById(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById missing err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestUserIdentityRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	identities := NewUserIdentityRepository(pool)

	created, err := identities.Create(ctx, domain.UserIdentity{
		UserId:          user.Id,
		Provider:        domain.GITHUB,
		ProviderSubject: "subject-1",
		CreatedAt:       time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	found, err := identities.FindByProviderSubject(ctx, domain.GITHUB, "subject-1")
	if err != nil || found.Id != created.Id || found.UserId != user.Id || found.Provider != domain.GITHUB {
		t.Fatalf("FindByProviderSubject = %+v, %v", found, err)
	}

	if _, err := identities.FindByProviderSubject(ctx, domain.GOOGLE, "subject-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other provider err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestUserMetadataRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	metadata := NewUserMetadataRepository(pool)

	if _, err := metadata.FindByKey(ctx, user.Id, domain.EmailVerificationExpiresAt); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByKey before upsert err = %v, want %v", err, domain.ErrNotFound)
	}

	now := time.Now().UTC()
	row := domain.UserMetadata{UserId: user.Id, Key: domain.EmailVerificationExpiresAt, Value: "first", CreatedAt: now, UpdatedAt: &now}
	first, err := metadata.Upsert(ctx, row)
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	row.Value = "second"
	second, err := metadata.Upsert(ctx, row)
	if err != nil {
		t.Fatalf("second Upsert: %v", err)
	}
	if second.Id != first.Id || second.Value != "second" {
		t.Fatalf("second Upsert = %+v, want row %d updated to %q", second, first.Id, "second")
	}

	found, err := metadata.FindByKey(ctx, user.Id, domain.EmailVerificationExpiresAt)
	if err != nil || found.Id != first.Id || found.Value != "second" {
		t.Fatalf("FindByKey = %+v, %v", found, err)
	}

	increments := []struct {
		at          time.Time
		resetBefore time.Time
		want        string
	}{
		{now, now.Add(-time.Minute), "1"},
		{now.Add(time.Second), now.Add(-time.Minute), "2"},
		{now.Add(2 * time.Second), now.Add(2 * time.Second), "1"},
	}
	for _, tt := range increments {
		incremented, err := metadata.Increment(ctx, user.Id, domain.FailedSignInAttempts, tt.at, tt.resetBefore)
		at := tt.at.Truncate(time.Microsecond)
		if err != nil || incremented.Value != tt.want || incremented.UpdatedAt == nil || !incremented.UpdatedAt.Equal(at) {
			t.Fatalf("Increment = %+v, %v, want value %q updated at %v", incremented, err, tt.want, at)
		}
	}
}

func TestTransactor_RollsBack(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	users := NewUserRepository(pool)
	boom := errors.New("boom")

	err := NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		if _, err := users.Create(ctx, newUser("alice@example.com")); err != nil {
			return err
		}
		if _, err := users.FindByEmail(ctx, "alice@example.com"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("WithinTx err = %v, want %v", err, boom)
	}
	if _, err := users.FindByEmail(ctx, "alice@example.com"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("after rollback err = %v, want %v", err, domain.ErrNotFound)
	}
}

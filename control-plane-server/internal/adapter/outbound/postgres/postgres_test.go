package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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
		TRUNCATE user_identities, user_metadata, user_totp, user_recovery_codes, environments, flags, flag_versions,
			invitations, api_keys, api_key_scopes, user_api_keys, project_members, member_roles, organization_members,
			organization_invitations, context_attributes, rollout_strategies, segments, change_requests,
			audit_events, oauth_used_refresh_tokens, oauth_grants, oauth_codes, oauth_clients RESTART IDENTITY;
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

func newTimeoutPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("BEACON_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BEACON_TEST_DATABASE_URL is not set")
	}
	pool, err := NewPool(context.Background(), PoolConfig{
		Url:                             url,
		LockTimeout:                     500 * time.Millisecond,
		StatementTimeout:                900 * time.Millisecond,
		IdleInTransactionSessionTimeout: 900 * time.Millisecond,
		TransactionTimeout:              time.Second,
	})
	if err != nil {
		t.Fatalf("connecting with timeouts: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

var firstPage = domain.PageRequest{Limit: domain.MaxPageLimit}

func items[T any](page domain.Page[T], err error) ([]T, error) {
	return page.Items, err
}

func newUser(email string) domain.User {
	return domain.User{Name: "Alice", Email: email, Password: new("hash"), CreatedAt: time.Now().UTC()}
}

func TestTranslate_TextPostgresRefuses(t *testing.T) {
	for _, code := range []string{"22021", "22P05"} {
		if err := translate(&pgconn.PgError{Code: code}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("translate(%s) = %v, want %v", code, err, domain.ErrInvalidInput)
		}
	}
	other := &pgconn.PgError{Code: "22P02"}
	if err := translate(other); !errors.Is(err, other) || errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("translate(22P02) = %v, want it unchanged", err)
	}
}

func TestTranslate_Timeouts(t *testing.T) {
	for _, code := range []string{queryCanceled, idleInTransactionTimeout, transactionTimeout} {
		if err := translate(&pgconn.PgError{Code: code}); !errors.Is(err, domain.ErrDatabaseBusy) {
			t.Fatalf("translate(%s) = %v, want %v", code, err, domain.ErrDatabaseBusy)
		}
	}
}

func TestNewPool_SetsTimeouts(t *testing.T) {
	ctx := context.Background()
	plain := newTestPool(t)
	timed := newTimeoutPool(t)
	for setting, want := range map[string]string{
		"lock_timeout":                        "500ms",
		"statement_timeout":                   "900ms",
		"idle_in_transaction_session_timeout": "900ms",
		"transaction_timeout":                 "1s",
	} {
		var value string
		if err := timed.QueryRow(ctx, "SHOW "+setting).Scan(&value); err != nil || value != want {
			t.Errorf("%s with timeouts = %q, %v, want %q", setting, value, err, want)
		}
		if err := plain.QueryRow(ctx, "SHOW "+setting).Scan(&value); err != nil || value != "0" {
			t.Errorf("%s without timeouts = %q, %v, want the server default, 0", setting, value, err)
		}
	}
}

func TestTimeouts(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	timed := newTimeoutPool(t)
	owner := createUser(t, pool, "owner@example.com")
	project := newProject(t, pool, owner.Id, "checkout")

	t.Run("a row lock wait answers a concurrent change", func(t *testing.T) {
		holder, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin: %v", err)
		}
		defer holder.Rollback(ctx)
		if err := NewTransactor(pool).LockProject(context.WithValue(ctx, txKey{}, holder), project.Id); err != nil {
			t.Fatalf("LockProject: %v", err)
		}
		start := time.Now()
		err = exec(ctx, timed, `UPDATE projects SET name = name WHERE id = $1`, project.Id)
		if waited := time.Since(start); !errors.Is(err, domain.ErrConcurrentChange) || waited < 500*time.Millisecond {
			t.Fatalf("UPDATE behind a held project = %v after %v, want %v after the 500ms lock timeout", err, waited, domain.ErrConcurrentChange)
		}
	})

	t.Run("a slow statement answers busy", func(t *testing.T) {
		if err := exec(ctx, timed, `SELECT pg_sleep(2)`); !errors.Is(err, domain.ErrDatabaseBusy) {
			t.Fatalf("a 2s statement = %v, want %v", err, domain.ErrDatabaseBusy)
		}
		var one int
		if err := timed.QueryRow(ctx, `SELECT 1`).Scan(&one); err != nil || one != 1 {
			t.Fatalf("a query after the timeout = %d, %v, want the pool still answering", one, err)
		}
	})

	t.Run("a slow transaction answers busy", func(t *testing.T) {
		err := NewTransactor(timed).WithinTx(ctx, func(ctx context.Context) error {
			if err := exec(ctx, timed, `SELECT pg_sleep(0.6)`); err != nil {
				return err
			}
			return exec(ctx, timed, `SELECT pg_sleep(0.6)`)
		})
		if !errors.Is(err, domain.ErrDatabaseBusy) {
			t.Fatalf("two 0.6s statements in one transaction = %v, want %v", err, domain.ErrDatabaseBusy)
		}
	})
}

func TestRepositories_RefuseTextPostgresCannotHold(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	users := NewUserRepository(pool)
	clients := NewOAuthClientRepository(pool)

	for _, tt := range []struct {
		name string
		call func() error
	}{
		{"NUL in TEXT", func() error {
			user := newUser("nul@example.com")
			user.Name = "a\x00b"
			_, err := users.Create(ctx, user)
			return err
		}},
		{"invalid UTF-8 in TEXT", func() error {
			user := newUser("utf8@example.com")
			user.Name = "caf\xe9"
			_, err := users.Create(ctx, user)
			return err
		}},
		{"NUL in JSONB", func() error {
			_, err := clients.Create(ctx, domain.OAuthClient{Key: "k3VqzBxr7y2MabcdEfgHiw", Name: "Claude", RedirectUris: []string{"https://a.example/\x00"},
				TokenEndpointAuthMethod: domain.OAuthAuthNone, CreatedAt: time.Now().UTC()})
			return err
		}},
		{"NUL in a lookup", func() error {
			_, err := clients.FindByKey(ctx, "a\x00b")
			return err
		}},
		{"NUL inside a transaction", func() error {
			return NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
				_, err := clients.FindByKey(ctx, "a\x00b")
				return err
			})
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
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
	updated, err := users.MarkEmailVerified(ctx, found.Id, verifiedAt)
	if err != nil {
		t.Fatalf("MarkEmailVerified: %v", err)
	}
	if *updated.Password != "hash" || updated.EmailVerifiedAt == nil || updated.Version != 1 {
		t.Fatalf("updated = %+v, want a verified email with the password and version unchanged", updated)
	}
	if _, err := users.MarkEmailVerified(ctx, found.Id, verifiedAt.Add(time.Hour)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second MarkEmailVerified err = %v, want %v so the first time is kept", err, domain.ErrNotFound)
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

func TestUserRepository_UpdateProfile(t *testing.T) {
	ctx := context.Background()
	users := NewUserRepository(newTestPool(t))
	created, err := users.Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	edited := created
	edited.Name = "Asha Rao"
	edited.Image = "https://cdn.example.com/a.png"
	edited.Email = "ignored@example.com"
	edited.Password = nil
	edited.Version = 7
	updated, err := users.UpdateProfile(ctx, edited)
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.Name != "Asha Rao" || updated.Image != "https://cdn.example.com/a.png" || updated.UpdatedAt == nil {
		t.Fatalf("updated = %+v, want the new name and picture with updated_at set", updated)
	}
	if updated.Email != "alice@example.com" || updated.Password == nil || *updated.Password != "hash" || updated.Version != 1 {
		t.Fatalf("updated = %+v, want the email, password and version unchanged", updated)
	}

	if _, err := users.Delete(ctx, updated.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := users.UpdateProfile(ctx, edited); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpdateProfile of a deleted user err = %v, want %v", err, domain.ErrNotFound)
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

	if err := identities.DeleteByUser(ctx, user.Id); err != nil {
		t.Fatalf("DeleteByUser: %v", err)
	}
	if _, err := identities.FindByProviderSubject(ctx, domain.GITHUB, "subject-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted identity err = %v, want %v", err, domain.ErrNotFound)
	}
	other, err := NewUserRepository(pool).Create(ctx, newUser("bob@example.com"))
	if err != nil {
		t.Fatalf("Create other user: %v", err)
	}
	relinked, err := identities.Create(ctx, domain.UserIdentity{UserId: other.Id, Provider: domain.GITHUB, ProviderSubject: "subject-1", CreatedAt: time.Now().UTC()})
	if err != nil || relinked.IsDeleted {
		t.Fatalf("Create after DeleteByUser = %+v, %v, want the freed subject linked again", relinked, err)
	}
	if found, err := identities.FindByProviderSubject(ctx, domain.GITHUB, "subject-1"); err != nil || found.UserId != other.Id {
		t.Fatalf("FindByProviderSubject = %+v, %v, want the new link to user %d", found, err, other.Id)
	}
	duplicate := domain.UserIdentity{UserId: user.Id, Provider: domain.GITHUB, ProviderSubject: "subject-1", CreatedAt: time.Now().UTC()}
	if _, err := identities.Create(ctx, duplicate); !errors.Is(err, domain.ErrIdentityLinked) {
		t.Fatalf("Create of a linked subject err = %v, want %v", err, domain.ErrIdentityLinked)
	}
}

func TestUserRepository_Delete(t *testing.T) {
	ctx := context.Background()
	users := NewUserRepository(newTestPool(t))
	created, err := users.Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	deleted, err := users.Delete(ctx, created.Id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !deleted.IsDeleted || deleted.Version != 2 || deleted.Name != "Alice" || deleted.Email != "alice@example.com" || deleted.UpdatedAt == nil {
		t.Fatalf("deleted = %+v, want a soft-deleted user at version 2 that keeps its name and email", deleted)
	}
	if _, err := users.Delete(ctx, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := users.FindByEmail(ctx, "alice@example.com"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByEmail after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	again, err := users.Create(ctx, newUser("Alice@example.com"))
	if err != nil || again.Id == created.Id {
		t.Fatalf("Create with the freed email = %+v, %v, want a new user", again, err)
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
		wantErr     error
	}{
		{now, now.Add(-time.Minute), "1", nil},
		{now.Add(time.Second), now.Add(-time.Minute), "2", nil},
		{now.Add(2 * time.Second), now.Add(-time.Minute), "", domain.ErrNotFound},
		{now.Add(3 * time.Second), now.Add(1500 * time.Millisecond), "1", nil},
	}
	for _, tt := range increments {
		incremented, err := metadata.Increment(ctx, user.Id, domain.FailedSignInAttempts, tt.at, tt.resetBefore, 2)
		if tt.wantErr != nil {
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Increment at the limit err = %v, want %v", err, tt.wantErr)
			}
			continue
		}
		at := tt.at.Truncate(time.Microsecond)
		if err != nil || incremented.Value != tt.want || incremented.UpdatedAt == nil || !incremented.UpdatedAt.Equal(at) {
			t.Fatalf("Increment = %+v, %v, want value %q updated at %v", incremented, err, tt.want, at)
		}
	}

	claims := []struct {
		at     time.Time
		before time.Time
		want   error
	}{
		{now, now.Add(-time.Minute), nil},
		{now.Add(time.Second), now.Add(-time.Minute), domain.ErrNotFound},
		{now.Add(2 * time.Second), now.Add(time.Second), nil},
	}
	for _, tt := range claims {
		row := domain.UserMetadata{UserId: user.Id, Key: domain.PasswordResetEmailSentAt, Value: tt.at.Format(time.RFC3339Nano), CreatedAt: tt.at, UpdatedAt: &tt.at}
		claimed, err := metadata.UpsertIfUpdatedBefore(ctx, row, tt.before)
		if !errors.Is(err, tt.want) || (tt.want == nil && claimed.Value != row.Value) {
			t.Fatalf("UpsertIfUpdatedBefore at %v = %+v, %v, want %v", tt.at, claimed, err, tt.want)
		}
	}

	if _, err := pool.Exec(ctx, `UPDATE user_metadata SET updated_at = NULL WHERE user_id = $1 AND key = $2`, user.Id, domain.PasswordResetEmailSentAt); err != nil {
		t.Fatalf("clearing updated_at: %v", err)
	}
	later := now.Add(time.Hour)
	stale := domain.UserMetadata{UserId: user.Id, Key: domain.PasswordResetEmailSentAt, Value: "later", CreatedAt: later, UpdatedAt: &later}
	if _, err := metadata.UpsertIfUpdatedBefore(ctx, stale, now.Add(time.Minute)); err != nil {
		t.Fatalf("UpsertIfUpdatedBefore over a null updated_at = %v, want the created_at to count", err)
	}
}

func TestUserTotpRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	totps := NewUserTotpRepository(pool)

	if _, err := totps.FindByUser(ctx, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByUser before setup err = %v, want %v", err, domain.ErrNotFound)
	}
	now := time.Now().UTC()
	pending, err := totps.UpsertPending(ctx, domain.UserTotp{UserId: user.Id, Secret: "first", CreatedAt: now})
	if err != nil || pending.Secret != "first" || pending.EnabledAt != nil {
		t.Fatalf("UpsertPending = %+v, %v, want a pending row", pending, err)
	}
	replaced, err := totps.UpsertPending(ctx, domain.UserTotp{UserId: user.Id, Secret: "second", CreatedAt: now})
	if err != nil || replaced.Id != pending.Id || replaced.Secret != "second" {
		t.Fatalf("second UpsertPending = %+v, %v, want row %d with the new secret", replaced, err, pending.Id)
	}

	if _, err := totps.Enable(ctx, pending.Id, "first", now, 100); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Enable with the replaced secret err = %v, want %v", err, domain.ErrNotFound)
	}
	enabled, err := totps.Enable(ctx, pending.Id, "second", now, 100)
	if err != nil || enabled.EnabledAt == nil || enabled.LastUsedStep != 100 {
		t.Fatalf("Enable = %+v, %v, want enabled at step 100", enabled, err)
	}
	if _, err := totps.Enable(ctx, pending.Id, "second", now, 101); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Enable err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := totps.UpsertPending(ctx, domain.UserTotp{UserId: user.Id, Secret: "third", CreatedAt: now}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpsertPending while on err = %v, want %v", err, domain.ErrNotFound)
	}

	for _, tt := range []struct {
		step uint64
		ok   bool
	}{{101, true}, {101, false}, {100, false}, {103, true}} {
		used, err := totps.UseStep(ctx, pending.Id, tt.step)
		if tt.ok && (err != nil || used.LastUsedStep != tt.step) {
			t.Fatalf("UseStep(%d) = %+v, %v, want step %d stored", tt.step, used, err, tt.step)
		}
		if !tt.ok && !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("UseStep(%d) err = %v, want %v", tt.step, err, domain.ErrNotFound)
		}
	}

	if err := totps.Delete(ctx, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := totps.FindByUser(ctx, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByUser after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	again, err := totps.UpsertPending(ctx, domain.UserTotp{UserId: user.Id, Secret: "fourth", CreatedAt: now})
	if err != nil || again.Id == pending.Id || again.LastUsedStep != 0 {
		t.Fatalf("UpsertPending after Delete = %+v, %v, want a new pending row", again, err)
	}
}

func TestUserRecoveryCodeRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	users := NewUserRepository(pool)
	alice, err := users.Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	bob, err := users.Create(ctx, newUser("bob@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	codes := NewUserRecoveryCodeRepository(pool)
	now := time.Now().UTC()

	if err := codes.Replace(ctx, alice.Id, []string{"a1", "a2", "a3"}, now); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if err := codes.Replace(ctx, bob.Id, []string{"b1"}, now); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if err := codes.Use(ctx, alice.Id, "a2", now); err != nil {
		t.Fatalf("Use: %v", err)
	}
	for _, tt := range []struct {
		name   string
		userId uint64
		hash   string
	}{{"used twice", alice.Id, "a2"}, {"another user's code", alice.Id, "b1"}, {"unknown code", alice.Id, "zz"}} {
		if err := codes.Use(ctx, tt.userId, tt.hash, now); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Use %s err = %v, want %v", tt.name, err, domain.ErrNotFound)
		}
	}
	if left, err := codes.CountUnused(ctx, alice.Id); err != nil || left != 2 {
		t.Fatalf("CountUnused = %d, %v, want 2", left, err)
	}

	if err := codes.Replace(ctx, alice.Id, []string{"a4", "a5"}, now); err != nil {
		t.Fatalf("second Replace: %v", err)
	}
	if err := codes.Use(ctx, alice.Id, "a1", now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Use of a replaced code err = %v, want %v", err, domain.ErrNotFound)
	}
	if left, err := codes.CountUnused(ctx, alice.Id); err != nil || left != 2 {
		t.Fatalf("CountUnused after Replace = %d, %v, want 2", left, err)
	}

	if err := codes.DeleteByUser(ctx, alice.Id); err != nil {
		t.Fatalf("DeleteByUser: %v", err)
	}
	if left, err := codes.CountUnused(ctx, alice.Id); err != nil || left != 0 {
		t.Fatalf("CountUnused after DeleteByUser = %d, %v, want 0", left, err)
	}
	if left, err := codes.CountUnused(ctx, bob.Id); err != nil || left != 1 {
		t.Fatalf("CountUnused for another user = %d, %v, want 1", left, err)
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

func walkPages[T any](t *testing.T, name string, find func(domain.PageRequest) (domain.Page[T], error), id func(T) uint64) []uint64 {
	t.Helper()
	all, err := find(firstPage)
	if err != nil || all.NextCursor != nil || len(all.Items) < 3 {
		t.Fatalf("%s first page = %d items, next cursor %v, %v; want 3 or more and no next cursor", name, len(all.Items), all.NextCursor, err)
	}
	var want []uint64
	for _, item := range all.Items {
		want = append(want, id(item))
	}
	var got []uint64
	page := domain.PageRequest{Limit: 2}
	for len(got) <= len(want) {
		result, err := find(page)
		if err != nil {
			t.Fatalf("%s %+v: %v", name, page, err)
		}
		for _, item := range result.Items {
			got = append(got, id(item))
		}
		if result.NextCursor == nil {
			break
		}
		if len(result.Items) != page.Limit {
			t.Fatalf("%s %+v = %d items with a next cursor, want %d", name, page, len(result.Items), page.Limit)
		}
		page.Cursor = *result.NextCursor
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s pages = %v, want %v", name, got, want)
	}
	return want
}

func TestListPages(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	carol := createUser(t, pool, "carol@example.com")
	checkout := newProject(t, pool, alice.Id, "checkout")
	search := newProject(t, pool, alice.Id, "search")
	billing := newProject(t, pool, alice.Id, "billing")
	for _, name := range []string{"cart", "payments"} {
		project := domain.Project{Key: name, Name: name, OrganizationId: checkout.OrganizationId, CreatedBy: alice.Id, CreatedAt: now}
		if _, err := NewProjectRepository(pool).Create(ctx, project); err != nil {
			t.Fatalf("Create %s: %v", name, err)
		}
	}
	newOrganizationMember(t, pool, billing.OrganizationId, alice.Id, domain.OWNER)
	newOrganizationMember(t, pool, checkout.OrganizationId, carol.Id, domain.OWNER)
	newOrganizationMember(t, pool, checkout.OrganizationId, alice.Id, domain.OWNER)
	newOrganizationMember(t, pool, checkout.OrganizationId, bob.Id, domain.MEMBER)
	newOrganizationMember(t, pool, search.OrganizationId, alice.Id, domain.OWNER)

	owner := builtInRole(t, pool, domain.OwnerRole)
	addMember(t, pool, checkout.Id, carol.Id, owner.Id)
	addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	addMember(t, pool, checkout.Id, bob.Id, owner.Id)
	newRole(t, pool, checkout.Id, alice.Id, "Release managers")
	newPolicy(t, pool, checkout.Id, alice.Id, "Releases", document(statement(domain.ALLOW, []string{domain.FlagUpdate}, "project/checkout")))

	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	newEnvironment(t, pool, alice.Id, checkout.Id, "staging")
	newEnvironment(t, pool, alice.Id, checkout.Id, "development")
	for i := range 3 {
		key := fmt.Sprintf("key-%d", i)
		flag := domain.Flag{EnvironmentId: production.Id, Key: key, Name: key, Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Id: "r1", Value: "true"}}, StartsAt: now, Version: 1, CreatedBy: alice.Id, CreatedAt: now}
		if _, err := NewFlagRepository(pool).Create(ctx, flag); err != nil {
			t.Fatalf("Create flag: %v", err)
		}
		email := fmt.Sprintf("invitee-%d@example.com", i)
		invitation := domain.Invitation{ProjectId: checkout.Id, Email: email, RoleId: owner.Id, TokenHash: "project-" + key, ExpiresAt: now.Add(time.Hour), CreatedBy: alice.Id, CreatedAt: now}
		if _, err := NewInvitationRepository(pool).Create(ctx, invitation); err != nil {
			t.Fatalf("Create invitation: %v", err)
		}
		organizationInvitation := domain.OrganizationInvitation{OrganizationId: checkout.OrganizationId, Email: email, Role: domain.MEMBER, TokenHash: "organization-" + key, ExpiresAt: now.Add(time.Hour), CreatedBy: alice.Id, CreatedAt: now}
		if _, err := NewOrganizationInvitationRepository(pool).Create(ctx, organizationInvitation); err != nil {
			t.Fatalf("Create organization invitation: %v", err)
		}
		apiKey := domain.ApiKey{Name: key, KeyHash: "project-" + key, KeyPrefix: fmt.Sprintf("bcn_%d", i), ProjectId: checkout.Id, CreatedBy: alice.Id, CreatedAt: now}
		if _, err := NewApiKeyRepository(pool).Create(ctx, apiKey); err != nil {
			t.Fatalf("Create API key: %v", err)
		}
		userApiKey := domain.UserApiKey{UserId: alice.Id, Name: key, KeyHash: "user-" + key, KeyPrefix: fmt.Sprintf("bcn_u_%d", i), CreatedAt: now}
		if _, err := NewUserApiKeyRepository(pool).Create(ctx, userApiKey); err != nil {
			t.Fatalf("Create personal API key: %v", err)
		}
	}

	access := NewAccessRepository(pool)
	organizations := NewOrganizationRepository(pool)
	walkPages(t, "FindAccessPage", func(page domain.PageRequest) (domain.Page[domain.Access], error) {
		return access.FindAccessPage(ctx, alice.Id, page)
	}, func(access domain.Access) uint64 { return access.ProjectId })
	walkPages(t, "FindOrganizationAccess", func(page domain.PageRequest) (domain.Page[domain.Access], error) {
		return access.FindOrganizationAccess(ctx, alice.Id, checkout.OrganizationId, page)
	}, func(access domain.Access) uint64 { return access.ProjectId })
	joined := walkPages(t, "FindByUser", func(page domain.PageRequest) (domain.Page[domain.OrganizationWithRole], error) {
		return organizations.FindByUser(ctx, alice.Id, page)
	}, func(organization domain.OrganizationWithRole) uint64 { return organization.Id })
	if !slices.Equal(joined, []uint64{billing.OrganizationId, checkout.OrganizationId, search.OrganizationId}) {
		t.Fatalf("FindByUser = %v, want alice's organizations in join order", joined)
	}
	joined = walkPages(t, "organization FindMembers", func(page domain.PageRequest) (domain.Page[domain.OrganizationMemberWithUser], error) {
		return organizations.FindMembers(ctx, checkout.OrganizationId, page)
	}, func(member domain.OrganizationMemberWithUser) uint64 { return member.UserId })
	if !slices.Equal(joined, []uint64{carol.Id, alice.Id, bob.Id}) {
		t.Fatalf("organization FindMembers = %v, want carol, alice and bob in join order", joined)
	}
	joined = walkPages(t, "project FindMembers", func(page domain.PageRequest) (domain.Page[domain.Member], error) {
		return access.FindMembers(ctx, checkout.Id, page)
	}, func(member domain.Member) uint64 { return member.UserId })
	if !slices.Equal(joined, []uint64{carol.Id, alice.Id, bob.Id}) {
		t.Fatalf("project FindMembers = %v, want carol, alice and bob in join order", joined)
	}
	walkPages(t, "FindPendingByOrganization", func(page domain.PageRequest) (domain.Page[domain.PendingOrganizationInvitation], error) {
		return NewOrganizationInvitationRepository(pool).FindPendingByOrganization(ctx, checkout.OrganizationId, page)
	}, func(invitation domain.PendingOrganizationInvitation) uint64 { return invitation.Id })
	walkPages(t, "FindPageByProject", func(page domain.PageRequest) (domain.Page[domain.Environment], error) {
		return NewEnvironmentRepository(pool).FindPageByProject(ctx, checkout.Id, page)
	}, func(environment domain.Environment) uint64 { return environment.Id })
	flagPage := walkPages(t, "FindByEnvironment", func(page domain.PageRequest) (domain.Page[domain.FlagSummary], error) {
		return NewFlagRepository(pool).FindByEnvironment(ctx, production.Id, domain.FlagFilter{}, page)
	}, func(flag domain.FlagSummary) uint64 { return flag.Id })
	versions := NewFlagVersionRepository(pool)
	snapshot := domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "key-0", Rules: []domain.FlagRule{}, StartsAt: now}
	for version := range uint64(5) {
		if err := versions.Create(ctx, []domain.FlagVersion{{FlagId: flagPage[0], Version: version + 1, Snapshot: snapshot, CreatedBy: alice.Id, CreatedAt: now}}); err != nil {
			t.Fatalf("Create flag version: %v", err)
		}
	}
	newest := walkPages(t, "flag version FindByFlag", func(page domain.PageRequest) (domain.Page[domain.FlagVersionWithAuthor], error) {
		return versions.FindByFlag(ctx, flagPage[0], page)
	}, func(version domain.FlagVersionWithAuthor) uint64 { return version.Version })
	if !slices.Equal(newest, []uint64{5, 4, 3, 2, 1}) {
		t.Fatalf("flag version FindByFlag = %v, want the newest version first", newest)
	}
	attributes := NewContextAttributeRepository(pool)
	for _, path := range []string{"Rider.city", "Device.os", "Rider.age", "Order.total", "order.id"} {
		if _, err := attributes.Create(ctx, domain.ContextAttribute{ProjectId: checkout.Id, Path: path, Type: domain.AttributeString, Version: 1, CreatedBy: alice.Id, CreatedAt: now}); err != nil {
			t.Fatalf("Create attribute: %v", err)
		}
	}
	byPath := walkPages(t, "attribute FindPageByProject", func(page domain.PageRequest) (domain.Page[domain.ContextAttribute], error) {
		return attributes.FindPageByProject(ctx, checkout.Id, page)
	}, func(attribute domain.ContextAttribute) uint64 { return attribute.Id })
	if !slices.Equal(byPath, []uint64{2, 4, 3, 1, 5}) {
		t.Fatalf("attribute FindPageByProject = %v, want ids in byte order of path", byPath)
	}
	walkPages(t, "FindPendingByProject", func(page domain.PageRequest) (domain.Page[domain.PendingInvitation], error) {
		return NewInvitationRepository(pool).FindPendingByProject(ctx, checkout.Id, page)
	}, func(invitation domain.PendingInvitation) uint64 { return invitation.Id })
	walkPages(t, "role FindByProject", func(page domain.PageRequest) (domain.Page[domain.RoleWithPolicies], error) {
		return NewRoleRepository(pool).FindByProject(ctx, checkout.Id, page)
	}, func(role domain.RoleWithPolicies) uint64 { return role.Id })
	walkPages(t, "policy FindByProject", func(page domain.PageRequest) (domain.Page[domain.Policy], error) {
		return NewPolicyRepository(pool).FindByProject(ctx, checkout.Id, page)
	}, func(policy domain.Policy) uint64 { return policy.Id })
	walkPages(t, "API key FindByProject", func(page domain.PageRequest) (domain.Page[domain.ScopedApiKey], error) {
		return NewApiKeyRepository(pool).FindByProject(ctx, checkout.Id, page)
	}, func(apiKey domain.ScopedApiKey) uint64 { return apiKey.Id })
	walkPages(t, "personal API key FindByUser", func(page domain.PageRequest) (domain.Page[domain.UserApiKey], error) {
		return NewUserApiKeyRepository(pool).FindByUser(ctx, alice.Id, page)
	}, func(apiKey domain.UserApiKey) uint64 { return apiKey.Id })
	audit := NewAuditEventRepository(pool)
	for i := range uint64(5) {
		if err := audit.Create(ctx, []domain.AuditEvent{{ProjectId: &checkout.Id, Type: domain.AuditRoleCreated, TargetId: i + 1, TargetName: "role", CreatedBy: alice.Id}}); err != nil {
			t.Fatalf("Create audit event: %v", err)
		}
	}
	newestEvents := walkPages(t, "audit FindByProject", func(page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
		return audit.FindByProject(ctx, checkout.Id, page)
	}, func(event domain.AuditEventWithActor) uint64 { return event.Id })
	if !slices.Equal(newestEvents, []uint64{5, 4, 3, 2, 1}) {
		t.Fatalf("audit FindByProject = %v, want the newest event first", newestEvents)
	}
	for i := range uint64(5) {
		if err := audit.Create(ctx, []domain.AuditEvent{{OrganizationId: &checkout.OrganizationId, Type: domain.AuditOrganizationUpdated, TargetId: i + 1, TargetName: "organization", CreatedBy: alice.Id}}); err != nil {
			t.Fatalf("Create organization audit event: %v", err)
		}
	}
	newestOrganizationEvents := walkPages(t, "audit FindByOrganization", func(page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
		return audit.FindByOrganization(ctx, checkout.OrganizationId, page)
	}, func(event domain.AuditEventWithActor) uint64 { return event.Id })
	if !slices.Equal(newestOrganizationEvents, []uint64{10, 9, 8, 7, 6}) {
		t.Fatalf("audit FindByOrganization = %v, want the newest event first", newestOrganizationEvents)
	}
}

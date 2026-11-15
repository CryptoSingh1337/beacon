package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type lockScope struct {
	name   string
	lock   func(transactor *Transactor, ctx context.Context, id uint64) error
	create func(t *testing.T, pool *pgxpool.Pool, owner domain.User, name string) uint64
	delete func(ctx context.Context, pool *pgxpool.Pool, id uint64, deletedBy uint64) error
}

var lockScopes = []lockScope{
	{
		name: "user",
		lock: (*Transactor).LockUser,
		create: func(t *testing.T, pool *pgxpool.Pool, _ domain.User, name string) uint64 {
			return createUser(t, pool, name+"@example.com").Id
		},
		delete: func(ctx context.Context, pool *pgxpool.Pool, id uint64, _ uint64) error {
			_, err := NewUserRepository(pool).Delete(ctx, id)
			return err
		},
	},
	{
		name: "organization",
		lock: (*Transactor).LockOrganization,
		create: func(t *testing.T, pool *pgxpool.Pool, owner domain.User, name string) uint64 {
			return newProject(t, pool, owner.Id, name).OrganizationId
		},
		delete: func(ctx context.Context, pool *pgxpool.Pool, id uint64, deletedBy uint64) error {
			_, err := NewOrganizationRepository(pool).Delete(ctx, id, deletedBy)
			return err
		},
	},
	{
		name: "project",
		lock: (*Transactor).LockProject,
		create: func(t *testing.T, pool *pgxpool.Pool, owner domain.User, name string) uint64 {
			return newProject(t, pool, owner.Id, name).Id
		},
		delete: func(ctx context.Context, pool *pgxpool.Pool, id uint64, deletedBy uint64) error {
			_, err := NewProjectRepository(pool).Delete(ctx, id, deletedBy)
			return err
		},
	},
}

func holdLock(t *testing.T, transactor *Transactor, scope lockScope, id uint64, whileHeld func(ctx context.Context) error) (release func() error) {
	t.Helper()
	held, released := make(chan struct{}), make(chan struct{})
	holder := make(chan error, 1)
	go func() {
		holder <- transactor.WithinTx(context.Background(), func(ctx context.Context) error {
			if err := scope.lock(transactor, ctx, id); err != nil {
				return err
			}
			if err := whileHeld(ctx); err != nil {
				return err
			}
			close(held)
			<-released
			return nil
		})
	}()
	select {
	case <-held:
	case err := <-holder:
		t.Fatalf("holding the %s lock: %v", scope.name, err)
	}
	return func() error {
		close(released)
		return <-holder
	}
}

func lockAfter(transactor *Transactor, scope lockScope, id uint64) (<-chan error, <-chan time.Time) {
	result, lockedAt := make(chan error, 1), make(chan time.Time, 1)
	go func() {
		result <- transactor.WithinTx(context.Background(), func(ctx context.Context) error {
			if err := scope.lock(transactor, ctx, id); err != nil {
				return err
			}
			lockedAt <- time.Now()
			return nil
		})
	}()
	return result, lockedAt
}

func noWork(context.Context) error {
	return nil
}

func TestTransactor_SecondLockWaitsForTheFirst(t *testing.T) {
	for _, scope := range lockScopes {
		t.Run(scope.name, func(t *testing.T) {
			pool := newTestPool(t)
			owner := createUser(t, pool, "owner@example.com")
			first, second := scope.create(t, pool, owner, "checkout"), scope.create(t, pool, owner, "search")
			transactor := NewTransactor(pool)

			release := holdLock(t, transactor, scope, first, noWork)
			other := transactor.WithinTx(context.Background(), func(ctx context.Context) error {
				return scope.lock(transactor, ctx, second)
			})
			if other != nil {
				t.Fatalf("lock of another %s while the first is held: %v, want no wait", scope.name, other)
			}

			waiter, lockedAt := lockAfter(transactor, scope, first)
			time.Sleep(200 * time.Millisecond)
			releasedAt := time.Now()
			if err := release(); err != nil {
				t.Fatalf("holder: %v", err)
			}
			if err := <-waiter; err != nil {
				t.Fatalf("waiter: %v", err)
			}
			if at := <-lockedAt; at.Before(releasedAt) {
				t.Fatalf("second lock taken at %v, before the first was released at %v", at, releasedAt)
			}
		})
	}
}

func TestTransactor_LockOfADeletedRow(t *testing.T) {
	for _, scope := range lockScopes {
		t.Run(scope.name, func(t *testing.T) {
			ctx := context.Background()
			pool := newTestPool(t)
			owner := createUser(t, pool, "owner@example.com")
			id := scope.create(t, pool, owner, "checkout")
			transactor := NewTransactor(pool)
			if err := scope.delete(ctx, pool, id, owner.Id); err != nil {
				t.Fatalf("delete: %v", err)
			}
			err := transactor.WithinTx(ctx, func(ctx context.Context) error {
				return scope.lock(transactor, ctx, id)
			})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("lock of a deleted %s err = %v, want %v", scope.name, err, domain.ErrNotFound)
			}
		})
	}
}

func TestTransactor_WaiterSeesTheDelete(t *testing.T) {
	for _, scope := range lockScopes {
		t.Run(scope.name, func(t *testing.T) {
			pool := newTestPool(t)
			owner := createUser(t, pool, "owner@example.com")
			id := scope.create(t, pool, owner, "checkout")
			transactor := NewTransactor(pool)

			release := holdLock(t, transactor, scope, id, func(ctx context.Context) error {
				return scope.delete(ctx, pool, id, owner.Id)
			})
			waiter, _ := lockAfter(transactor, scope, id)
			time.Sleep(200 * time.Millisecond)
			if err := release(); err != nil {
				t.Fatalf("holder: %v", err)
			}
			if err := <-waiter; !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("waiter err = %v, want %v once the %s it waited for is deleted", err, domain.ErrNotFound, scope.name)
			}
		})
	}
}

func TestTransactor_LockTimeout(t *testing.T) {
	for _, scope := range lockScopes {
		t.Run(scope.name, func(t *testing.T) {
			pool := newTestPool(t)
			owner := createUser(t, pool, "owner@example.com")
			id := scope.create(t, pool, owner, "checkout")
			transactor := &Transactor{pool: pool, lockTimeout: 100 * time.Millisecond}

			release := holdLock(t, transactor, scope, id, noWork)
			waiter, _ := lockAfter(transactor, scope, id)
			err := <-waiter
			if releaseErr := release(); releaseErr != nil {
				t.Fatalf("holder: %v", releaseErr)
			}
			if !errors.Is(err, domain.ErrConcurrentChange) {
				t.Fatalf("waiter err = %v, want %v after the lock timeout", err, domain.ErrConcurrentChange)
			}
		})
	}
}

func TestTransactor_NestedLocksJoinTheTransaction(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	owner := createUser(t, pool, "owner@example.com")
	project := newProject(t, pool, owner.Id, "checkout")
	transactor := &Transactor{pool: pool, lockTimeout: 200 * time.Millisecond}

	err := transactor.WithinTx(ctx, func(ctx context.Context) error {
		if err := transactor.LockUser(ctx, owner.Id); err != nil {
			return err
		}
		return transactor.WithinOrganizationTx(ctx, project.OrganizationId, func(ctx context.Context) error {
			return transactor.WithinProjectTx(ctx, project.Id, func(ctx context.Context) error {
				if err := transactor.LockOrganization(ctx, project.OrganizationId); err != nil {
					return err
				}
				return transactor.LockProject(ctx, project.Id)
			})
		})
	})
	if err != nil {
		t.Fatalf("nested locks: %v, want them to join one transaction and take each lock once", err)
	}
}

func TestTransactor_LockNeedsATransaction(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	owner := createUser(t, pool, "owner@example.com")
	transactor := NewTransactor(pool)
	if err := transactor.LockUser(ctx, owner.Id); !errors.Is(err, errNoTransaction) {
		t.Fatalf("lock outside a transaction err = %v, want %v", err, errNoTransaction)
	}
}

func TestTranslate_ConcurrencyErrors(t *testing.T) {
	for _, code := range []string{deadlockDetected, lockNotAvailable} {
		if err := translate(&pgconn.PgError{Code: code}); !errors.Is(err, domain.ErrConcurrentChange) {
			t.Fatalf("translate(%s) = %v, want %v", code, err, domain.ErrConcurrentChange)
		}
	}
}

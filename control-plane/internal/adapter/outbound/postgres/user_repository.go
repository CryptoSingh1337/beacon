package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/domain"
)

const userColumns = `id, name, email, password, image, email_verified_at, password_changed_at,
	locked_until, version, is_deleted, created_at, updated_at`

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindById(ctx context.Context, id uint64) (domain.User, error) {
	return queryOne(ctx, r.pool, toUserDomain, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return queryOne(ctx, r.pool, toUserDomain, `SELECT `+userColumns+` FROM users WHERE lower(email) = lower($1) AND NOT is_deleted`, email)
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	e := toUserEntity(user)
	return queryOne(ctx, r.pool, toUserDomain, `
		INSERT INTO users (name, email, password, image, email_verified_at, password_changed_at,
			locked_until, is_deleted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+userColumns,
		e.Name, e.Email, e.Password, e.Image, e.EmailVerifiedAt, e.PasswordChangedAt,
		e.LockedUntil, e.IsDeleted, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *UserRepository) Update(ctx context.Context, user domain.User) (domain.User, error) {
	e := toUserEntity(user)
	return queryOne(ctx, r.pool, toUserDomain, `
		UPDATE users SET name = $2, email = $3, image = $4, email_verified_at = $5, locked_until = $6,
			is_deleted = $7, updated_at = $8
		WHERE id = $1
		RETURNING `+userColumns,
		e.Id, e.Name, e.Email, e.Image, e.EmailVerifiedAt, e.LockedUntil, e.IsDeleted, e.UpdatedAt,
	)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, user domain.User) (domain.User, error) {
	e := toUserEntity(user)
	return queryOne(ctx, r.pool, toUserDomain, `
		UPDATE users SET password = $2, password_changed_at = $3, email_verified_at = $4, updated_at = $5,
			version = version + 1
		WHERE id = $1 AND version = $6
		RETURNING `+userColumns,
		e.Id, e.Password, e.PasswordChangedAt, e.EmailVerifiedAt, e.UpdatedAt, e.Version,
	)
}

func (r *UserRepository) IncrementVersion(ctx context.Context, id uint64, updatedAt time.Time) (domain.User, error) {
	return queryOne(ctx, r.pool, toUserDomain, `
		UPDATE users SET version = version + 1, updated_at = $2
		WHERE id = $1
		RETURNING `+userColumns,
		id, updatedAt,
	)
}

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const userTotpColumns = `id, user_id, secret, enabled_at, last_used_step, is_deleted, created_at, updated_at`

type UserTotpRepository struct {
	pool *pgxpool.Pool
}

func NewUserTotpRepository(pool *pgxpool.Pool) *UserTotpRepository {
	return &UserTotpRepository{pool: pool}
}

func (r *UserTotpRepository) FindByUser(ctx context.Context, userId uint64) (domain.UserTotp, error) {
	return queryOne(ctx, r.pool, toUserTotpDomain, `
		SELECT `+userTotpColumns+` FROM user_totp
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

func (r *UserTotpRepository) UpsertPending(ctx context.Context, totp domain.UserTotp) (domain.UserTotp, error) {
	e := toUserTotpEntity(totp)
	return queryOne(ctx, r.pool, toUserTotpDomain, `
		INSERT INTO user_totp (user_id, secret, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) WHERE NOT is_deleted
		DO UPDATE SET secret = EXCLUDED.secret, last_used_step = 0, created_at = EXCLUDED.created_at
		WHERE user_totp.enabled_at IS NULL
		RETURNING `+userTotpColumns,
		e.UserId, e.Secret, e.CreatedAt,
	)
}

func (r *UserTotpRepository) Enable(ctx context.Context, id uint64, secret string, enabledAt time.Time, step uint64) (domain.UserTotp, error) {
	return queryOne(ctx, r.pool, toUserTotpDomain, `
		UPDATE user_totp SET enabled_at = $3, last_used_step = $4
		WHERE id = $1 AND secret = $2 AND enabled_at IS NULL AND NOT is_deleted
		RETURNING `+userTotpColumns,
		id, secret, enabledAt, step,
	)
}

func (r *UserTotpRepository) UseStep(ctx context.Context, id uint64, step uint64) (domain.UserTotp, error) {
	return queryOne(ctx, r.pool, toUserTotpDomain, `
		UPDATE user_totp SET last_used_step = $2
		WHERE id = $1 AND last_used_step < $2 AND enabled_at IS NOT NULL AND NOT is_deleted
		RETURNING `+userTotpColumns,
		id, step,
	)
}

func (r *UserTotpRepository) Delete(ctx context.Context, userId uint64) error {
	return exec(ctx, r.pool, `
		UPDATE user_totp SET is_deleted = TRUE
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

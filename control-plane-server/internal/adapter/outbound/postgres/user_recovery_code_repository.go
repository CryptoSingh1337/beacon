package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRecoveryCodeRepository struct {
	pool *pgxpool.Pool
}

func NewUserRecoveryCodeRepository(pool *pgxpool.Pool) *UserRecoveryCodeRepository {
	return &UserRecoveryCodeRepository{pool: pool}
}

func (r *UserRecoveryCodeRepository) Replace(ctx context.Context, userId uint64, codeHashes []string, createdAt time.Time) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE user_recovery_codes SET is_deleted = TRUE
			WHERE user_id = $1 AND NOT is_deleted
		)
		INSERT INTO user_recovery_codes (user_id, code_hash, created_at)
		SELECT $1, code_hash, $3 FROM unnest($2::text[]) AS code_hash`,
		userId, codeHashes, createdAt,
	)
}

func (r *UserRecoveryCodeRepository) Use(ctx context.Context, userId uint64, codeHash string, usedAt time.Time) error {
	_, err := queryOne(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		UPDATE user_recovery_codes SET used_at = $3
		WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL AND NOT is_deleted
		RETURNING id`,
		userId, codeHash, usedAt,
	)
	return err
}

func (r *UserRecoveryCodeRepository) CountUnused(ctx context.Context, userId uint64) (int, error) {
	return queryOne(ctx, r.pool, func(p CountProjection) int { return p.Count }, `
		SELECT count(*)::integer AS count FROM user_recovery_codes
		WHERE user_id = $1 AND used_at IS NULL AND NOT is_deleted`,
		userId,
	)
}

func (r *UserRecoveryCodeRepository) DeleteByUser(ctx context.Context, userId uint64) error {
	return exec(ctx, r.pool, `
		UPDATE user_recovery_codes SET is_deleted = TRUE
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

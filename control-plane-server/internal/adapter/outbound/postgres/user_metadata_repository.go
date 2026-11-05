package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const userMetadataColumns = `id, user_id, key, value, is_deleted, created_at, updated_at`

type UserMetadataRepository struct {
	pool *pgxpool.Pool
}

func NewUserMetadataRepository(pool *pgxpool.Pool) *UserMetadataRepository {
	return &UserMetadataRepository{pool: pool}
}

func (r *UserMetadataRepository) FindByKey(ctx context.Context, userId uint64, key string) (domain.UserMetadata, error) {
	return queryOne(ctx, r.pool, toUserMetadataDomain, `
		SELECT `+userMetadataColumns+` FROM user_metadata
		WHERE user_id = $1 AND key = $2 AND NOT is_deleted`,
		userId, key,
	)
}

func (r *UserMetadataRepository) Upsert(ctx context.Context, metadata domain.UserMetadata) (domain.UserMetadata, error) {
	e := toUserMetadataEntity(metadata)
	return queryOne(ctx, r.pool, toUserMetadataDomain, `
		INSERT INTO user_metadata (user_id, key, value, is_deleted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, key) WHERE NOT is_deleted
		DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at
		RETURNING `+userMetadataColumns,
		e.UserId, e.Key, e.Value, e.IsDeleted, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *UserMetadataRepository) UpsertIfUpdatedBefore(ctx context.Context, metadata domain.UserMetadata, before time.Time) (domain.UserMetadata, error) {
	e := toUserMetadataEntity(metadata)
	return queryOne(ctx, r.pool, toUserMetadataDomain, `
		INSERT INTO user_metadata (user_id, key, value, is_deleted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, key) WHERE NOT is_deleted
		DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at
		WHERE COALESCE(user_metadata.updated_at, user_metadata.created_at) < $7
		RETURNING `+userMetadataColumns,
		e.UserId, e.Key, e.Value, e.IsDeleted, e.CreatedAt, e.UpdatedAt, before,
	)
}

func (r *UserMetadataRepository) Increment(ctx context.Context, userId uint64, key string, now time.Time, resetBefore time.Time, limit int) (domain.UserMetadata, error) {
	return queryOne(ctx, r.pool, toUserMetadataDomain, `
		INSERT INTO user_metadata (user_id, key, value, is_deleted, created_at, updated_at)
		VALUES ($1, $2, '1', FALSE, $3, $3)
		ON CONFLICT (user_id, key) WHERE NOT is_deleted
		DO UPDATE SET value = CASE WHEN user_metadata.updated_at >= $4
				THEN user_metadata.value::integer + 1 ELSE 1 END::text,
			updated_at = EXCLUDED.updated_at
		WHERE user_metadata.updated_at < $4 OR user_metadata.value::integer < $5
		RETURNING `+userMetadataColumns,
		userId, key, now, resetBefore, limit,
	)
}

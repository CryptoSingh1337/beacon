package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const userApiKeyColumns = `id, user_id, name, key_hash, key_prefix, last_used_at, expires_at, is_deleted,
	created_at, updated_at`

type UserApiKeyRepository struct {
	pool *pgxpool.Pool
}

func NewUserApiKeyRepository(pool *pgxpool.Pool) *UserApiKeyRepository {
	return &UserApiKeyRepository{pool: pool}
}

func (r *UserApiKeyRepository) Create(ctx context.Context, apiKey domain.UserApiKey) (domain.UserApiKey, error) {
	e := toUserApiKeyEntity(apiKey)
	return queryOne(ctx, r.pool, toUserApiKeyDomain, `
		INSERT INTO user_api_keys (user_id, name, key_hash, key_prefix, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+userApiKeyColumns,
		e.UserId, e.Name, e.KeyHash, e.KeyPrefix, e.ExpiresAt, e.CreatedAt,
	)
}

func (r *UserApiKeyRepository) FindByUser(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.UserApiKey], error) {
	return queryPage(ctx, r.pool, toUserApiKeyDomain, func(e UserApiKeyEntity) uint64 { return e.Id }, page, `
		SELECT `+userApiKeyColumns+` FROM user_api_keys
		WHERE user_id = $1 AND id > $2 AND NOT is_deleted
		ORDER BY id
		LIMIT $3`, userId,
	)
}

func (r *UserApiKeyRepository) FindByHash(ctx context.Context, keyHash string) (domain.UserApiKey, error) {
	return queryOne(ctx, r.pool, toUserApiKeyDomain, `
		SELECT `+userApiKeyColumns+` FROM user_api_keys
		WHERE key_hash = $1`,
		keyHash,
	)
}

func (r *UserApiKeyRepository) MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error {
	return exec(ctx, r.pool, `
		UPDATE user_api_keys SET last_used_at = $2
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at <= $3)`,
		id, usedAt, lastUsedBefore,
	)
}

func (r *UserApiKeyRepository) Delete(ctx context.Context, userId uint64, id uint64) (domain.UserApiKey, error) {
	return queryOne(ctx, r.pool, toUserApiKeyDomain, `
		UPDATE user_api_keys SET is_deleted = TRUE
		WHERE id = $1 AND user_id = $2 AND NOT is_deleted
		RETURNING `+userApiKeyColumns,
		id, userId,
	)
}

func (r *UserApiKeyRepository) DeleteByUser(ctx context.Context, userId uint64) error {
	return exec(ctx, r.pool, `
		UPDATE user_api_keys SET is_deleted = TRUE
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const apiKeyColumns = `id, name, key_hash, key_prefix, project_id, last_used_at, expires_at, is_deleted, created_by,
	updated_by, created_at, updated_at`

const apiKeyScopeColumns = `id, api_key_id, action_id, is_deleted, created_by, created_at`

const scopedApiKeySelect = `
	SELECT k.id, k.project_id, k.name, k.key_prefix, u.name AS created_by, k.last_used_at, k.expires_at, k.created_at,
		(
			SELECT COALESCE(json_agg(json_build_object('action_id', a.id, 'action', a.name) ORDER BY a.name), '[]')
			FROM api_key_scopes s
			JOIN actions a ON a.id = s.action_id AND NOT a.is_deleted
			WHERE s.api_key_id = k.id AND NOT s.is_deleted
		) AS scopes
	FROM api_keys k
	JOIN users u ON u.id = k.created_by
	WHERE k.project_id = $1 AND NOT k.is_deleted`

type ApiKeyRepository struct {
	pool *pgxpool.Pool
}

func NewApiKeyRepository(pool *pgxpool.Pool) *ApiKeyRepository {
	return &ApiKeyRepository{pool: pool}
}

func (r *ApiKeyRepository) Create(ctx context.Context, apiKey domain.ApiKey) (domain.ApiKey, error) {
	e := toApiKeyEntity(apiKey)
	return queryOne(ctx, r.pool, toApiKeyDomain, `
		INSERT INTO api_keys (name, key_hash, key_prefix, project_id, expires_at, is_deleted, created_by, created_at,
			updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+apiKeyColumns,
		e.Name, e.KeyHash, e.KeyPrefix, e.ProjectId, e.ExpiresAt, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *ApiKeyRepository) AddScope(ctx context.Context, scope domain.ApiKeyScope) (domain.ApiKeyScope, error) {
	e := toApiKeyScopeEntity(scope)
	return queryOne(ctx, r.pool, toApiKeyScopeDomain, `
		INSERT INTO api_key_scopes (api_key_id, action_id, is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+apiKeyScopeColumns,
		e.ApiKeyId, e.ActionId, e.IsDeleted, e.CreatedBy, e.CreatedAt,
	)
}

func (r *ApiKeyRepository) FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.ScopedApiKey], error) {
	return queryPage(ctx, r.pool, toScopedApiKeyDomain, func(p ScopedApiKeyProjection) uint64 { return p.Id }, page, scopedApiKeySelect+`
		AND k.id > $2
		ORDER BY k.id
		LIMIT $3`,
		projectId,
	)
}

func (r *ApiKeyRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.ScopedApiKey, error) {
	return queryOne(ctx, r.pool, toScopedApiKeyDomain, scopedApiKeySelect+`
		AND k.id = $2`,
		projectId, id,
	)
}

func (r *ApiKeyRepository) FindByHash(ctx context.Context, keyHash string) (domain.AuthenticatedApiKey, error) {
	return queryOne(ctx, r.pool, toAuthenticatedApiKeyDomain, `
		SELECT k.id, k.name, k.project_id, p.key AS project_key, k.created_by, k.last_used_at, k.expires_at, k.is_deleted,
			(
				SELECT COALESCE(json_agg(a.name ORDER BY a.name), '[]')
				FROM api_key_scopes s
				JOIN actions a ON a.id = s.action_id AND NOT a.is_deleted
				WHERE s.api_key_id = k.id AND NOT s.is_deleted
			) AS scopes
		FROM api_keys k
		JOIN projects p ON p.id = k.project_id
		WHERE k.key_hash = $1`,
		keyHash,
	)
}

func (r *ApiKeyRepository) MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error {
	return exec(ctx, r.pool, `
		UPDATE api_keys SET last_used_at = $2
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at <= $3)`,
		id, usedAt, lastUsedBefore,
	)
}

func (r *ApiKeyRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ApiKey, error) {
	return queryOne(ctx, r.pool, toApiKeyDomain, `
		UPDATE api_keys SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+apiKeyColumns,
		id, projectId, deletedBy,
	)
}

func (r *ApiKeyRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE api_keys SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

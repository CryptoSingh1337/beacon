package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const oauthGrantColumns = `id, user_id, oauth_client_id, redirect_uri, access_token_hash, access_token_expires_at,
	refresh_token_hash, refresh_token_expires_at, last_used_at, is_deleted, created_at, updated_at`

const oauthGrantWithClientSelect = `
	SELECT g.id, g.user_id, g.oauth_client_id, g.redirect_uri, g.access_token_hash, g.access_token_expires_at,
		g.refresh_token_hash, g.refresh_token_expires_at, g.last_used_at, g.is_deleted, g.created_at, g.updated_at,
		c.key AS client_key, c.name AS client_name
	FROM oauth_grants g
	JOIN oauth_clients c ON c.id = g.oauth_client_id`

type OAuthGrantRepository struct {
	pool *pgxpool.Pool
}

func NewOAuthGrantRepository(pool *pgxpool.Pool) *OAuthGrantRepository {
	return &OAuthGrantRepository{pool: pool}
}

func (r *OAuthGrantRepository) Create(ctx context.Context, grant domain.OAuthGrant) (domain.OAuthGrant, error) {
	e := toOAuthGrantEntity(grant)
	return queryOne(ctx, r.pool, toOAuthGrantDomain, `
		INSERT INTO oauth_grants (user_id, oauth_client_id, redirect_uri, access_token_hash, access_token_expires_at,
			refresh_token_hash, refresh_token_expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+oauthGrantColumns,
		e.UserId, e.OAuthClientId, e.RedirectUri, e.AccessTokenHash, e.AccessTokenExpiresAt, e.RefreshTokenHash,
		e.RefreshTokenExpiresAt, e.CreatedAt,
	)
}

func (r *OAuthGrantRepository) FindByAccessTokenHash(ctx context.Context, accessTokenHash string) (domain.OAuthGrant, error) {
	return queryOne(ctx, r.pool, toOAuthGrantProjectionDomain, oauthGrantWithClientSelect+`
		WHERE g.access_token_hash = $1`,
		accessTokenHash,
	)
}

func (r *OAuthGrantRepository) FindByRefreshTokenHash(ctx context.Context, refreshTokenHash string) (domain.OAuthGrant, error) {
	return queryOne(ctx, r.pool, toOAuthGrantDomain, `
		SELECT `+oauthGrantColumns+` FROM oauth_grants
		WHERE refresh_token_hash = $1`,
		refreshTokenHash,
	)
}

func (r *OAuthGrantRepository) Rotate(ctx context.Context, grant domain.OAuthGrant, previousRefreshTokenHash string, usedAt time.Time) (domain.OAuthGrant, error) {
	e := toOAuthGrantEntity(grant)
	return queryOne(ctx, r.pool, toOAuthGrantDomain, `
		WITH rotated AS (
			UPDATE oauth_grants SET access_token_hash = $3, access_token_expires_at = $4, refresh_token_hash = $5,
				refresh_token_expires_at = $6
			WHERE id = $1 AND refresh_token_hash = $2 AND NOT is_deleted
			RETURNING `+oauthGrantColumns+`
		), used AS (
			INSERT INTO oauth_used_refresh_tokens (oauth_grant_id, refresh_token_hash, created_at)
			SELECT id, $2, $7 FROM rotated
		)
		SELECT `+oauthGrantColumns+` FROM rotated`,
		e.Id, previousRefreshTokenHash, e.AccessTokenHash, e.AccessTokenExpiresAt, e.RefreshTokenHash,
		e.RefreshTokenExpiresAt, usedAt,
	)
}

func (r *OAuthGrantRepository) RevokeByUsedRefreshToken(ctx context.Context, refreshTokenHash string, oauthClientId uint64, usedBefore time.Time) (domain.OAuthGrant, error) {
	return queryOne(ctx, r.pool, toOAuthGrantDomain, `
		UPDATE oauth_grants SET is_deleted = TRUE
		WHERE id = (SELECT oauth_grant_id FROM oauth_used_refresh_tokens WHERE refresh_token_hash = $1 AND created_at <= $3)
			AND oauth_client_id = $2 AND NOT is_deleted
		RETURNING `+oauthGrantColumns,
		refreshTokenHash, oauthClientId, usedBefore,
	)
}

func (r *OAuthGrantRepository) FindByUser(ctx context.Context, userId uint64, now time.Time, page domain.PageRequest) (domain.Page[domain.OAuthGrant], error) {
	return queryPage(ctx, r.pool, toOAuthGrantProjectionDomain, func(p OAuthGrantProjection) uint64 { return p.Id }, page, oauthGrantWithClientSelect+`
		WHERE g.user_id = $1 AND NOT g.is_deleted AND g.refresh_token_expires_at > $2 AND g.id > $3
		ORDER BY g.id
		LIMIT $4`, userId, now,
	)
}

func (r *OAuthGrantRepository) MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error {
	return exec(ctx, r.pool, `
		UPDATE oauth_grants SET last_used_at = $2
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at <= $3)`,
		id, usedAt, lastUsedBefore,
	)
}

func (r *OAuthGrantRepository) Delete(ctx context.Context, userId uint64, id uint64) (domain.OAuthGrant, error) {
	return queryOne(ctx, r.pool, toOAuthGrantDomain, `
		UPDATE oauth_grants SET is_deleted = TRUE
		WHERE id = $1 AND user_id = $2 AND NOT is_deleted
		RETURNING `+oauthGrantColumns,
		id, userId,
	)
}

func (r *OAuthGrantRepository) DeleteByUser(ctx context.Context, userId uint64) error {
	return exec(ctx, r.pool, `
		UPDATE oauth_grants SET is_deleted = TRUE
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

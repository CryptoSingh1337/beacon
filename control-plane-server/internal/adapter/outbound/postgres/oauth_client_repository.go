package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const oauthClientColumns = `id, key, name, redirect_uris, token_endpoint_auth_method, secret_hash, created_at`

type OAuthClientRepository struct {
	pool *pgxpool.Pool
}

func NewOAuthClientRepository(pool *pgxpool.Pool) *OAuthClientRepository {
	return &OAuthClientRepository{pool: pool}
}

func (r *OAuthClientRepository) Create(ctx context.Context, client domain.OAuthClient) (domain.OAuthClient, error) {
	e := toOAuthClientEntity(client)
	return queryOne(ctx, r.pool, toOAuthClientDomain, `
		INSERT INTO oauth_clients (key, name, redirect_uris, token_endpoint_auth_method, secret_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+oauthClientColumns,
		e.Key, e.Name, e.RedirectUris, e.TokenEndpointAuthMethod, e.SecretHash, e.CreatedAt,
	)
}

func (r *OAuthClientRepository) FindByKey(ctx context.Context, key string) (domain.OAuthClient, error) {
	return queryOne(ctx, r.pool, toOAuthClientDomain, `
		SELECT `+oauthClientColumns+` FROM oauth_clients
		WHERE key = $1`,
		key,
	)
}

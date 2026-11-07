package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const oauthCodeColumns = `id, code_hash, oauth_client_id, user_id, redirect_uri, code_challenge, expires_at, used_at,
	created_at`

type OAuthCodeRepository struct {
	pool *pgxpool.Pool
}

func NewOAuthCodeRepository(pool *pgxpool.Pool) *OAuthCodeRepository {
	return &OAuthCodeRepository{pool: pool}
}

func (r *OAuthCodeRepository) Create(ctx context.Context, code domain.OAuthCode) (domain.OAuthCode, error) {
	e := toOAuthCodeEntity(code)
	return queryOne(ctx, r.pool, toOAuthCodeDomain, `
		INSERT INTO oauth_codes (code_hash, oauth_client_id, user_id, redirect_uri, code_challenge, expires_at,
			created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+oauthCodeColumns,
		e.CodeHash, e.OAuthClientId, e.UserId, e.RedirectUri, e.CodeChallenge, e.ExpiresAt, e.CreatedAt,
	)
}

func (r *OAuthCodeRepository) Use(ctx context.Context, codeHash string, usedAt time.Time) (domain.OAuthCode, error) {
	return queryOne(ctx, r.pool, toOAuthCodeDomain, `
		UPDATE oauth_codes SET used_at = $2
		WHERE code_hash = $1 AND used_at IS NULL AND expires_at > $2
		RETURNING `+oauthCodeColumns,
		codeHash, usedAt,
	)
}

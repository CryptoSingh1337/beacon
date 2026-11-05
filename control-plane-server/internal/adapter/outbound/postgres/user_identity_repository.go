package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const userIdentityColumns = `id, user_id, provider, provider_subject, is_deleted, created_at, updated_at`

type UserIdentityRepository struct {
	pool *pgxpool.Pool
}

func NewUserIdentityRepository(pool *pgxpool.Pool) *UserIdentityRepository {
	return &UserIdentityRepository{pool: pool}
}

func (r *UserIdentityRepository) FindByProviderSubject(ctx context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error) {
	return queryOne(ctx, r.pool, toUserIdentityDomain, `
		SELECT `+userIdentityColumns+` FROM user_identities
		WHERE provider = $1 AND provider_subject = $2 AND NOT is_deleted`,
		provider, subject,
	)
}

func (r *UserIdentityRepository) Create(ctx context.Context, identity domain.UserIdentity) (domain.UserIdentity, error) {
	e := toUserIdentityEntity(identity)
	return queryOne(ctx, r.pool, toUserIdentityDomain, `
		INSERT INTO user_identities (user_id, provider, provider_subject, is_deleted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+userIdentityColumns,
		e.UserId, e.Provider, e.ProviderSubject, e.IsDeleted, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *UserIdentityRepository) DeleteByUser(ctx context.Context, userId uint64) error {
	return exec(ctx, r.pool, `
		UPDATE user_identities SET is_deleted = TRUE
		WHERE user_id = $1 AND NOT is_deleted`,
		userId,
	)
}

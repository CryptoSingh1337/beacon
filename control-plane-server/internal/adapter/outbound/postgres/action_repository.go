package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const actionColumns = `id, name, description, is_deleted, created_at, updated_at`

type ActionRepository struct {
	pool *pgxpool.Pool
}

func NewActionRepository(pool *pgxpool.Pool) *ActionRepository {
	return &ActionRepository{pool: pool}
}

func (r *ActionRepository) FindAll(ctx context.Context) ([]domain.Action, error) {
	return queryAll(ctx, r.pool, toActionDomain, `SELECT `+actionColumns+` FROM actions WHERE NOT is_deleted ORDER BY id`)
}

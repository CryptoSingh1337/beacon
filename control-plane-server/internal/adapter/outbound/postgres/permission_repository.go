package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const permissionColumns = `id, name, description, is_deleted, created_at, updated_at`

type PermissionRepository struct {
	pool *pgxpool.Pool
}

func NewPermissionRepository(pool *pgxpool.Pool) *PermissionRepository {
	return &PermissionRepository{pool: pool}
}

func (r *PermissionRepository) FindAll(ctx context.Context) ([]domain.Permission, error) {
	return queryAll(ctx, r.pool, toPermissionDomain, `SELECT `+permissionColumns+` FROM permissions WHERE NOT is_deleted ORDER BY id`)
}

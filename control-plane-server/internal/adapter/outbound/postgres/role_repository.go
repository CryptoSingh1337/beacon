package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const roleColumns = `id, name, description, is_deleted, created_at, updated_at`

type RoleRepository struct {
	pool *pgxpool.Pool
}

func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{pool: pool}
}

func (r *RoleRepository) FindByName(ctx context.Context, name string) (domain.Role, error) {
	return queryOne(ctx, r.pool, toRoleDomain, `SELECT `+roleColumns+` FROM roles WHERE name = $1 AND NOT is_deleted`, name)
}

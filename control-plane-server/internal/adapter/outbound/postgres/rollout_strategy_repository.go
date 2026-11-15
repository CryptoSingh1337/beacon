package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const rolloutStrategyColumns = `id, project_id, name, description, type, config, version, is_deleted, created_by,
	updated_by, created_at, updated_at`

type RolloutStrategyRepository struct {
	pool *pgxpool.Pool
}

func NewRolloutStrategyRepository(pool *pgxpool.Pool) *RolloutStrategyRepository {
	return &RolloutStrategyRepository{pool: pool}
}

func (r *RolloutStrategyRepository) Create(ctx context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error) {
	e := toRolloutStrategyEntity(strategy)
	return queryOne(ctx, r.pool, toRolloutStrategyDomain, `
		INSERT INTO rollout_strategies (project_id, name, description, type, config, version, is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+rolloutStrategyColumns,
		e.ProjectId, e.Name, e.Description, e.Type, e.Config, e.Version, e.IsDeleted, e.CreatedBy, e.CreatedAt,
	)
}

func (r *RolloutStrategyRepository) FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.RolloutStrategy], error) {
	return queryPage(ctx, r.pool, toRolloutStrategyDomain, func(e RolloutStrategyEntity) uint64 { return e.Id }, page, `
		SELECT `+rolloutStrategyColumns+` FROM rollout_strategies
		WHERE project_id = $1 AND NOT is_deleted AND id > $2
		ORDER BY id
		LIMIT $3`,
		projectId,
	)
}

func (r *RolloutStrategyRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.RolloutStrategy, error) {
	return queryOne(ctx, r.pool, toRolloutStrategyDomain, `
		SELECT `+rolloutStrategyColumns+` FROM rollout_strategies
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted`,
		id, projectId,
	)
}

func (r *RolloutStrategyRepository) Update(ctx context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error) {
	e := toRolloutStrategyEntity(strategy)
	return queryOne(ctx, r.pool, toRolloutStrategyDomain, `
		UPDATE rollout_strategies SET name = $4, description = $5, type = $6, config = $7, updated_by = $8,
			version = version + 1
		WHERE id = $1 AND project_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+rolloutStrategyColumns,
		e.Id, e.ProjectId, e.Version, e.Name, e.Description, e.Type, e.Config, e.UpdatedBy,
	)
}

func (r *RolloutStrategyRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.RolloutStrategy, error) {
	return queryOne(ctx, r.pool, toRolloutStrategyDomain, `
		UPDATE rollout_strategies SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+rolloutStrategyColumns,
		id, projectId, deletedBy,
	)
}

func (r *RolloutStrategyRepository) DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE rollout_strategies SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = ANY($1::bigint[]) AND NOT is_deleted`,
		projectIds, deletedBy,
	)
}

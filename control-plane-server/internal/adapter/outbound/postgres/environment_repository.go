package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const environmentColumns = `id, project_id, key, name, description, is_deleted, created_by, updated_by, created_at, updated_at`

type EnvironmentRepository struct {
	pool *pgxpool.Pool
}

func NewEnvironmentRepository(pool *pgxpool.Pool) *EnvironmentRepository {
	return &EnvironmentRepository{pool: pool}
}

func (r *EnvironmentRepository) Create(ctx context.Context, environment domain.Environment) (domain.Environment, error) {
	e := toEnvironmentEntity(environment)
	return queryOne(ctx, r.pool, toEnvironmentDomain, `
		INSERT INTO environments (project_id, key, name, description, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+environmentColumns,
		e.ProjectId, e.Key, e.Name, e.Description, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *EnvironmentRepository) FindByProject(ctx context.Context, projectId uint64) ([]domain.Environment, error) {
	return queryAll(ctx, r.pool, toEnvironmentDomain, `
		SELECT `+environmentColumns+` FROM environments
		WHERE project_id = $1 AND NOT is_deleted
		ORDER BY id`,
		projectId,
	)
}

func (r *EnvironmentRepository) FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Environment], error) {
	return queryPage(ctx, r.pool, toEnvironmentDomain, func(e EnvironmentEntity) uint64 { return e.Id }, page, `
		SELECT `+environmentColumns+` FROM environments
		WHERE project_id = $1 AND id > $2 AND NOT is_deleted
		ORDER BY id
		LIMIT $3`,
		projectId, page.Cursor, page.Limit+1,
	)
}

func (r *EnvironmentRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.Environment, error) {
	return queryOne(ctx, r.pool, toEnvironmentDomain, `
		SELECT `+environmentColumns+` FROM environments
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted`,
		id, projectId,
	)
}

func (r *EnvironmentRepository) Update(ctx context.Context, environment domain.Environment) (domain.Environment, error) {
	e := toEnvironmentEntity(environment)
	return queryOne(ctx, r.pool, toEnvironmentDomain, `
		UPDATE environments SET name = $3, description = $4, updated_by = $5
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+environmentColumns,
		e.Id, e.ProjectId, e.Name, e.Description, e.UpdatedBy,
	)
}

func (r *EnvironmentRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Environment, error) {
	return queryOne(ctx, r.pool, toEnvironmentDomain, `
		UPDATE environments SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+environmentColumns,
		id, projectId, deletedBy,
	)
}

func (r *EnvironmentRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE environments SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const contextAttributeColumns = `id, project_id, path, type, description, allowed_values, identifier, version, is_deleted,
	created_by, updated_by, created_at, updated_at`

type ContextAttributeRepository struct {
	pool *pgxpool.Pool
}

func NewContextAttributeRepository(pool *pgxpool.Pool) *ContextAttributeRepository {
	return &ContextAttributeRepository{pool: pool}
}

func (r *ContextAttributeRepository) Create(ctx context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error) {
	e := toContextAttributeEntity(attribute)
	return queryOne(ctx, r.pool, toContextAttributeDomain, `
		INSERT INTO context_attributes (project_id, path, type, description, allowed_values, identifier, version,
			is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+contextAttributeColumns,
		e.ProjectId, e.Path, e.Type, e.Description, e.AllowedValues, e.Identifier, e.Version, e.IsDeleted, e.CreatedBy,
		e.CreatedAt,
	)
}

func (r *ContextAttributeRepository) FindByProject(ctx context.Context, projectId uint64) ([]domain.ContextAttribute, error) {
	return queryAll(ctx, r.pool, toContextAttributeDomain, `
		SELECT `+contextAttributeColumns+` FROM context_attributes
		WHERE project_id = $1 AND NOT is_deleted
		ORDER BY path COLLATE "C", id`,
		projectId,
	)
}

func (r *ContextAttributeRepository) FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.ContextAttribute], error) {
	return queryPage(ctx, r.pool, toContextAttributeDomain, func(e ContextAttributeEntity) uint64 { return e.Id }, page, `
		SELECT `+contextAttributeColumns+` FROM context_attributes
		WHERE project_id = $1 AND NOT is_deleted
			AND ($2::bigint = 0 OR (path COLLATE "C", id) > (SELECT path COLLATE "C", id FROM context_attributes WHERE id = $2 AND project_id = $1))
		ORDER BY path COLLATE "C", id
		LIMIT $3`,
		projectId,
	)
}

func (r *ContextAttributeRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.ContextAttribute, error) {
	return queryOne(ctx, r.pool, toContextAttributeDomain, `
		SELECT `+contextAttributeColumns+` FROM context_attributes
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted`,
		id, projectId,
	)
}

func (r *ContextAttributeRepository) FindByPath(ctx context.Context, projectId uint64, path string) (domain.ContextAttribute, error) {
	return queryOne(ctx, r.pool, toContextAttributeDomain, `
		SELECT `+contextAttributeColumns+` FROM context_attributes
		WHERE project_id = $1 AND path = $2 AND NOT is_deleted`,
		projectId, path,
	)
}

func (r *ContextAttributeRepository) Update(ctx context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error) {
	e := toContextAttributeEntity(attribute)
	return queryOne(ctx, r.pool, toContextAttributeDomain, `
		UPDATE context_attributes SET type = $4, description = $5, allowed_values = $6, identifier = $7, updated_by = $8,
			version = version + 1
		WHERE id = $1 AND project_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+contextAttributeColumns,
		e.Id, e.ProjectId, e.Version, e.Type, e.Description, e.AllowedValues, e.Identifier, e.UpdatedBy,
	)
}

func (r *ContextAttributeRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ContextAttribute, error) {
	return queryOne(ctx, r.pool, toContextAttributeDomain, `
		UPDATE context_attributes SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+contextAttributeColumns,
		id, projectId, deletedBy,
	)
}

func (r *ContextAttributeRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE context_attributes SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

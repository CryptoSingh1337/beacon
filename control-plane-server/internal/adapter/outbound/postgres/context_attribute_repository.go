package postgres

import (
	"context"
	"time"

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
	created, err := r.CreateMany(ctx, []domain.ContextAttribute{attribute})
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	return created[0], nil
}

func (r *ContextAttributeRepository) CreateMany(ctx context.Context, attributes []domain.ContextAttribute) ([]domain.ContextAttribute, error) {
	if len(attributes) == 0 {
		return []domain.ContextAttribute{}, nil
	}
	var projectIds, versions, createdBy []uint64
	var paths, types []string
	var descriptions, allowedValues []*string
	var identifiers, isDeleted []bool
	var createdAt []time.Time
	for _, attribute := range attributes {
		e := toContextAttributeEntity(attribute)
		var allowed *string
		if e.AllowedValues != nil {
			text, err := jsonText(e.AllowedValues)
			if err != nil {
				return nil, err
			}
			allowed = &text
		}
		projectIds, paths, types = append(projectIds, e.ProjectId), append(paths, e.Path), append(types, string(e.Type))
		descriptions, allowedValues, identifiers = append(descriptions, e.Description), append(allowedValues, allowed), append(identifiers, e.Identifier)
		versions, isDeleted = append(versions, e.Version), append(isDeleted, e.IsDeleted)
		createdBy, createdAt = append(createdBy, e.CreatedBy), append(createdAt, e.CreatedAt)
	}
	return queryAll(ctx, r.pool, toContextAttributeDomain, `
		INSERT INTO context_attributes (project_id, path, type, description, allowed_values, identifier, version,
			is_deleted, created_by, created_at)
		SELECT project_id, path, type, description, allowed_values::jsonb, identifier, version, is_deleted, created_by,
			created_at
		FROM unnest($1::bigint[], $2::text[], $3::text[], $4::text[], $5::text[], $6::boolean[], $7::bigint[],
			$8::boolean[], $9::bigint[], $10::timestamptz[])
			WITH ORDINALITY AS a (project_id, path, type, description, allowed_values, identifier, version, is_deleted,
				created_by, created_at, position)
		ORDER BY position
		RETURNING `+contextAttributeColumns,
		projectIds, paths, types, descriptions, allowedValues, identifiers, versions, isDeleted, createdBy, createdAt,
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

func (r *ContextAttributeRepository) DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE context_attributes SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = ANY($1::bigint[]) AND NOT is_deleted`,
		projectIds, deletedBy,
	)
}

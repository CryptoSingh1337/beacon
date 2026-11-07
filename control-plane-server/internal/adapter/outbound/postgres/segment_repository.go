package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const segmentColumns = `id, project_id, key, name, description, expression, version, is_deleted, created_by, updated_by,
	created_at, updated_at`

type SegmentRepository struct {
	pool *pgxpool.Pool
}

func NewSegmentRepository(pool *pgxpool.Pool) *SegmentRepository {
	return &SegmentRepository{pool: pool}
}

func (r *SegmentRepository) Create(ctx context.Context, segment domain.Segment) (domain.Segment, error) {
	e := toSegmentEntity(segment)
	return queryOne(ctx, r.pool, toSegmentDomain, `
		INSERT INTO segments (project_id, key, name, description, expression, version, is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+segmentColumns,
		e.ProjectId, e.Key, e.Name, e.Description, e.Expression, e.Version, e.IsDeleted, e.CreatedBy, e.CreatedAt,
	)
}

func (r *SegmentRepository) FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Segment], error) {
	return queryPage(ctx, r.pool, toSegmentDomain, func(e SegmentEntity) uint64 { return e.Id }, page, `
		SELECT `+segmentColumns+` FROM segments
		WHERE project_id = $1 AND NOT is_deleted AND id > $2
		ORDER BY id
		LIMIT $3`,
		projectId,
	)
}

func (r *SegmentRepository) FindByAttributeText(ctx context.Context, projectId uint64, text string, page domain.PageRequest) (domain.Page[domain.Segment], error) {
	return queryPage(ctx, r.pool, toSegmentDomain, func(e SegmentEntity) uint64 { return e.Id }, page, `
		SELECT `+segmentColumns+` FROM segments
		WHERE project_id = $1 AND NOT is_deleted AND strpos(expression, $2) > 0 AND id > $3
		ORDER BY id
		LIMIT $4`,
		projectId, text,
	)
}

func (r *SegmentRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.Segment, error) {
	return queryOne(ctx, r.pool, toSegmentDomain, `
		SELECT `+segmentColumns+` FROM segments
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted`,
		id, projectId,
	)
}

func (r *SegmentRepository) FindByKeys(ctx context.Context, projectId uint64, keys []string) ([]domain.Segment, error) {
	return queryAll(ctx, r.pool, toSegmentDomain, `
		SELECT `+segmentColumns+` FROM segments
		WHERE project_id = $1 AND key = ANY($2::text[]) AND NOT is_deleted
		ORDER BY id`,
		projectId, keys,
	)
}

func (r *SegmentRepository) FindByKeysForShare(ctx context.Context, projectId uint64, keys []string) ([]domain.Segment, error) {
	return queryAll(ctx, r.pool, toSegmentDomain, `
		SELECT `+segmentColumns+` FROM segments
		WHERE project_id = $1 AND key = ANY($2::text[]) AND NOT is_deleted
		ORDER BY id
		FOR SHARE`,
		projectId, keys,
	)
}

func (r *SegmentRepository) LockById(ctx context.Context, projectId uint64, id uint64) (domain.Segment, error) {
	return queryOne(ctx, r.pool, toSegmentDomain, `
		SELECT `+segmentColumns+` FROM segments
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		FOR UPDATE`,
		id, projectId,
	)
}

func (r *SegmentRepository) Update(ctx context.Context, segment domain.Segment) (domain.Segment, error) {
	e := toSegmentEntity(segment)
	return queryOne(ctx, r.pool, toSegmentDomain, `
		UPDATE segments SET name = $4, description = $5, expression = $6, updated_by = $7, version = version + 1
		WHERE id = $1 AND project_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+segmentColumns,
		e.Id, e.ProjectId, e.Version, e.Name, e.Description, e.Expression, e.UpdatedBy,
	)
}

func (r *SegmentRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Segment, error) {
	return queryOne(ctx, r.pool, toSegmentDomain, `
		UPDATE segments SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		RETURNING `+segmentColumns,
		id, projectId, deletedBy,
	)
}

func (r *SegmentRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE segments SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

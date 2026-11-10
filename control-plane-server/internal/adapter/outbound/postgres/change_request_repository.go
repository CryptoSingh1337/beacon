package postgres

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const changeRequestColumns = `id, project_id, environment_id, type, status, target_name, change, is_deleted, created_by,
	updated_by, created_at, updated_at`

const projectChangeRequests = `
	SELECT r.id, r.project_id, r.environment_id, r.type, r.status, r.target_name, r.change, r.is_deleted, r.created_by,
	       r.updated_by, r.created_at, r.updated_at,
	       a.name AS author_name, a.email AS author_email, a.image AS author_image,
	       u.name AS resolver_name, u.email AS resolver_email, u.image AS resolver_image
	FROM change_requests r
	JOIN users a ON a.id = r.created_by
	LEFT JOIN users u ON u.id = r.updated_by
	WHERE r.project_id = $1 AND NOT r.is_deleted`

type ChangeRequestRepository struct {
	pool *pgxpool.Pool
}

func NewChangeRequestRepository(pool *pgxpool.Pool) *ChangeRequestRepository {
	return &ChangeRequestRepository{pool: pool}
}

func (r *ChangeRequestRepository) Create(ctx context.Context, request domain.ChangeRequest) (domain.ChangeRequest, error) {
	e := toChangeRequestEntity(request)
	return queryOne(ctx, r.pool, toChangeRequestDomain, `
		INSERT INTO change_requests (project_id, environment_id, type, status, target_name, change, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+changeRequestColumns,
		e.ProjectId, e.EnvironmentId, e.Type, e.Status, e.TargetName, e.Change, e.CreatedBy, e.CreatedAt,
	)
}

func (r *ChangeRequestRepository) FindPageByProject(ctx context.Context, projectId uint64, filter domain.ChangeRequestFilter, page domain.PageRequest) (domain.Page[domain.ChangeRequestWithActors], error) {
	if page.Cursor == 0 {
		page.Cursor = math.MaxInt64
	}
	return queryPage(ctx, r.pool, toChangeRequestWithActorsDomain, func(p ChangeRequestWithActorsProjection) uint64 { return p.Id }, page,
		projectChangeRequests+`
			AND (r.environment_id IS NULL OR r.environment_id = ANY($2::bigint[]))
			AND ($3 = '' OR r.status = $3)
			AND ($4::bigint IS NULL OR r.environment_id = $4)
			AND r.id < $5::bigint
		ORDER BY r.id DESC
		LIMIT $6`,
		projectId, filter.ReadableEnvironmentIds, string(filter.Status), filter.EnvironmentId,
	)
}

func (r *ChangeRequestRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.ChangeRequestWithActors, error) {
	return queryOne(ctx, r.pool, toChangeRequestWithActorsDomain, projectChangeRequests+` AND r.id = $2`, projectId, id)
}

func (r *ChangeRequestRepository) FindPending(ctx context.Context, projectId uint64, environmentId *uint64) ([]domain.ChangeRequest, error) {
	return queryAll(ctx, r.pool, toChangeRequestDomain, `
		SELECT `+changeRequestColumns+` FROM change_requests
		WHERE project_id = $1 AND environment_id IS NOT DISTINCT FROM $2::bigint AND status = $3 AND NOT is_deleted
		ORDER BY id`,
		projectId, environmentId, domain.ChangeRequestPending,
	)
}

func (r *ChangeRequestRepository) LockById(ctx context.Context, projectId uint64, id uint64) (domain.ChangeRequest, error) {
	return queryOne(ctx, r.pool, toChangeRequestDomain, `
		SELECT `+changeRequestColumns+` FROM change_requests
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted
		FOR UPDATE`,
		id, projectId,
	)
}

func (r *ChangeRequestRepository) SetStatus(ctx context.Context, projectId uint64, id uint64, status domain.ChangeRequestStatus, updatedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE change_requests SET status = $3, updated_by = $4
		WHERE id = $1 AND project_id = $2 AND NOT is_deleted`,
		id, projectId, status, updatedBy,
	)
}

func (r *ChangeRequestRepository) DeleteByEnvironment(ctx context.Context, environmentId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE change_requests SET is_deleted = TRUE, updated_by = $2
		WHERE environment_id = $1 AND NOT is_deleted`,
		environmentId, deletedBy,
	)
}

func (r *ChangeRequestRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE change_requests SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

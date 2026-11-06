package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const policyColumns = `id, project_id, name, description, document, version, is_deleted, created_by, updated_by,
	created_at, updated_at`

const visiblePolicies = `SELECT ` + policyColumns + ` FROM policies
	WHERE (project_id = $1 OR project_id IS NULL) AND NOT is_deleted`

type PolicyRepository struct {
	pool *pgxpool.Pool
}

func NewPolicyRepository(pool *pgxpool.Pool) *PolicyRepository {
	return &PolicyRepository{pool: pool}
}

func (r *PolicyRepository) FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Policy], error) {
	return queryPage(ctx, r.pool, toPolicyDomain, func(e PolicyEntity) uint64 { return e.Id }, page,
		visiblePolicies+` AND id > $2 ORDER BY id LIMIT $3`,
		projectId,
	)
}

func (r *PolicyRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.Policy, error) {
	return queryOne(ctx, r.pool, toPolicyDomain, visiblePolicies+` AND id = $2`, projectId, id)
}

func (r *PolicyRepository) FindByName(ctx context.Context, projectId uint64, name string) (domain.Policy, error) {
	return queryOne(ctx, r.pool, toPolicyDomain, visiblePolicies+` AND lower(name) = lower($2) LIMIT 1`, projectId, name)
}

func (r *PolicyRepository) FindByIds(ctx context.Context, projectId uint64, ids []uint64) ([]domain.Policy, error) {
	return queryAll(ctx, r.pool, toPolicyDomain, visiblePolicies+` AND id = ANY($2::bigint[])`, projectId, ids)
}

func (r *PolicyRepository) FindByIdsForShare(ctx context.Context, projectId uint64, ids []uint64) ([]domain.Policy, error) {
	return queryAll(ctx, r.pool, toPolicyDomain, visiblePolicies+` AND id = ANY($2::bigint[]) FOR SHARE`, projectId, ids)
}

func (r *PolicyRepository) LockById(ctx context.Context, projectId uint64, id uint64) (domain.Policy, error) {
	return queryOne(ctx, r.pool, toPolicyDomain, visiblePolicies+` AND id = $2 FOR UPDATE`, projectId, id)
}

func (r *PolicyRepository) IsInUse(ctx context.Context, id uint64) (bool, error) {
	return queryOne(ctx, r.pool, func(p InUseProjection) bool { return p.InUse }, `
		SELECT EXISTS (
			SELECT 1 FROM role_policies rp
			JOIN roles r ON r.id = rp.role_id AND NOT r.is_deleted
			WHERE rp.policy_id = $1 AND NOT rp.is_deleted
		) AS in_use`,
		id,
	)
}

func (r *PolicyRepository) Create(ctx context.Context, policy domain.Policy) (domain.Policy, error) {
	e := toPolicyEntity(policy)
	return queryOne(ctx, r.pool, toPolicyDomain, `
		INSERT INTO policies (project_id, name, description, document, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+policyColumns,
		e.ProjectId, e.Name, e.Description, e.Document, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *PolicyRepository) Update(ctx context.Context, policy domain.Policy) (domain.Policy, error) {
	e := toPolicyEntity(policy)
	return queryOne(ctx, r.pool, toPolicyDomain, `
		UPDATE policies SET name = $4, description = $5, document = $6, updated_by = $7, version = version + 1
		WHERE id = $1 AND project_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+policyColumns,
		e.Id, e.ProjectId, e.Version, e.Name, e.Description, e.Document, e.UpdatedBy,
	)
}

func (r *PolicyRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE policies SET is_deleted = TRUE, updated_by = $3
			WHERE id = $1 AND project_id = $2 AND NOT is_deleted
			RETURNING id
		)
		UPDATE role_policies SET is_deleted = TRUE, updated_by = $3
		WHERE policy_id IN (SELECT id FROM deleted) AND NOT is_deleted`,
		id, projectId, deletedBy,
	)
}

func (r *PolicyRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE policies SET is_deleted = TRUE, updated_by = $2
			WHERE project_id = $1 AND NOT is_deleted
			RETURNING id
		)
		UPDATE role_policies SET is_deleted = TRUE, updated_by = $2
		WHERE policy_id IN (SELECT id FROM deleted) AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

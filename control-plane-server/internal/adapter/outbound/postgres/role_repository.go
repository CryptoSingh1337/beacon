package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const roleColumns = `id, project_id, name, description, version, is_deleted, created_by, updated_by, created_at, updated_at`

const visibleRoles = `SELECT ` + roleColumns + ` FROM roles
	WHERE (project_id = $1 OR project_id IS NULL) AND NOT is_deleted`

const roleWithPoliciesSelect = `
	SELECT r.id, r.project_id, r.name, r.description, r.version, r.created_at, r.updated_at,
		(
			SELECT COALESCE(json_agg(json_build_object('id', p.id, 'name', p.name) ORDER BY p.id), '[]')
			FROM role_policies rp
			JOIN policies p ON p.id = rp.policy_id AND NOT p.is_deleted
			WHERE rp.role_id = r.id AND NOT rp.is_deleted
		) AS policies
	FROM roles r
	WHERE (r.project_id = $1 OR r.project_id IS NULL) AND NOT r.is_deleted`

type RoleRepository struct {
	pool *pgxpool.Pool
}

func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{pool: pool}
}

func (r *RoleRepository) FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.RoleWithPolicies], error) {
	return queryPage(ctx, r.pool, toRoleWithPoliciesDomain, func(p RoleWithPoliciesProjection) uint64 { return p.Id }, page,
		roleWithPoliciesSelect+` AND r.id > $2 ORDER BY r.id LIMIT $3`,
		projectId,
	)
}

func (r *RoleRepository) FindById(ctx context.Context, projectId uint64, id uint64) (domain.RoleWithPolicies, error) {
	return queryOne(ctx, r.pool, toRoleWithPoliciesDomain, roleWithPoliciesSelect+` AND r.id = $2`, projectId, id)
}

func (r *RoleRepository) FindByName(ctx context.Context, projectId uint64, name string) (domain.Role, error) {
	return queryOne(ctx, r.pool, toRoleDomain, visibleRoles+` AND lower(name) = lower($2) LIMIT 1`, projectId, name)
}

func (r *RoleRepository) FindByIdsForShare(ctx context.Context, projectId uint64, ids []uint64) ([]domain.Role, error) {
	return queryAll(ctx, r.pool, toRoleDomain, visibleRoles+` AND id = ANY($2::bigint[]) FOR SHARE`, projectId, ids)
}

func (r *RoleRepository) LockById(ctx context.Context, projectId uint64, id uint64) (domain.Role, error) {
	return queryOne(ctx, r.pool, toRoleDomain, visibleRoles+` AND id = $2 FOR UPDATE`, projectId, id)
}

func (r *RoleRepository) IsInUse(ctx context.Context, id uint64, now time.Time) (bool, error) {
	return queryOne(ctx, r.pool, func(p InUseProjection) bool { return p.InUse }, `
		SELECT EXISTS (
			SELECT 1 FROM member_roles mr
			JOIN project_members pm ON pm.id = mr.member_id AND NOT pm.is_deleted
			WHERE mr.role_id = $1 AND NOT mr.is_deleted
		) OR EXISTS (
			SELECT 1 FROM invitations
			WHERE role_id = $1 AND accepted_at IS NULL AND expires_at > $2 AND NOT is_deleted
		) AS in_use`,
		id, now,
	)
}

func (r *RoleRepository) Create(ctx context.Context, role domain.Role) (domain.Role, error) {
	e := toRoleEntity(role)
	return queryOne(ctx, r.pool, toRoleDomain, `
		INSERT INTO roles (project_id, name, description, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+roleColumns,
		e.ProjectId, e.Name, e.Description, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *RoleRepository) Update(ctx context.Context, role domain.Role) (domain.Role, error) {
	e := toRoleEntity(role)
	return queryOne(ctx, r.pool, toRoleDomain, `
		UPDATE roles SET name = $4, description = $5, updated_by = $6, version = version + 1
		WHERE id = $1 AND project_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+roleColumns,
		e.Id, e.ProjectId, e.Version, e.Name, e.Description, e.UpdatedBy,
	)
}

func (r *RoleRepository) SetPolicies(ctx context.Context, roleId uint64, policyIds []uint64, setBy uint64, setAt time.Time) error {
	return exec(ctx, r.pool, `
		WITH removed AS (
			UPDATE role_policies SET is_deleted = TRUE, updated_by = $3
			WHERE role_id = $1 AND NOT is_deleted AND NOT (policy_id = ANY(COALESCE($2::bigint[], '{}')))
		)
		INSERT INTO role_policies (role_id, policy_id, is_deleted, created_by, created_at)
		SELECT $1, policy_id, FALSE, $3, $4 FROM unnest($2::bigint[]) AS policy_id
		ON CONFLICT (role_id, policy_id) WHERE NOT is_deleted DO NOTHING`,
		roleId, policyIds, setBy, setAt,
	)
}

func (r *RoleRepository) Delete(ctx context.Context, id uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE roles SET is_deleted = TRUE, updated_by = $2
			WHERE id = $1 AND NOT is_deleted
			RETURNING id
		)
		UPDATE role_policies SET is_deleted = TRUE, updated_by = $2
		WHERE role_id IN (SELECT id FROM deleted) AND NOT is_deleted`,
		id, deletedBy,
	)
}

func (r *RoleRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE roles SET is_deleted = TRUE, updated_by = $2
			WHERE project_id = $1 AND NOT is_deleted
			RETURNING id
		)
		UPDATE role_policies SET is_deleted = TRUE, updated_by = $2
		WHERE role_id IN (SELECT id FROM deleted) AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

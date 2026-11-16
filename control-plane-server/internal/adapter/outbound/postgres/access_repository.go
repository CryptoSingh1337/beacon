package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const projectMemberColumns = `id, project_id, user_id, policy, version, is_deleted, created_by, updated_by, created_at, updated_at`

const memberSelect = `
	SELECT pm.id AS member_id, u.id AS user_id, u.name, u.email, u.image, pm.policy, pm.version, pm.created_at AS joined_at,
		(
			SELECT COALESCE(json_agg(json_build_object('id', r.id, 'name', r.name) ORDER BY r.id), '[]')
			FROM member_roles mr
			JOIN roles r ON r.id = mr.role_id AND NOT r.is_deleted
			WHERE mr.member_id = pm.id AND NOT mr.is_deleted
		) AS roles
	FROM project_members pm
	JOIN users u ON u.id = pm.user_id
	WHERE pm.project_id = $1 AND NOT pm.is_deleted`

const accessSelect = `
	SELECT pr.id AS project_id, pr.key AS project_key, pm.policy,
		om.role IN ($3, $4) OR EXISTS (
			SELECT 1 FROM member_roles mr
			JOIN roles r ON r.id = mr.role_id AND NOT r.is_deleted
			WHERE mr.member_id = pm.id AND NOT mr.is_deleted AND r.project_id IS NULL AND r.name = $2
		) AS owner,
		(
			SELECT COALESCE(json_agg(r.name ORDER BY r.id), '[]')
			FROM member_roles mr
			JOIN roles r ON r.id = mr.role_id AND NOT r.is_deleted
			WHERE mr.member_id = pm.id AND NOT mr.is_deleted
		) AS roles,
		(
			SELECT COALESCE(jsonb_agg(p.document ORDER BY p.id), '[]')
			FROM member_roles mr
			JOIN roles r ON r.id = mr.role_id AND NOT r.is_deleted
			JOIN role_policies rp ON rp.role_id = r.id AND NOT rp.is_deleted
			JOIN policies p ON p.id = rp.policy_id AND NOT p.is_deleted
			WHERE mr.member_id = pm.id AND NOT mr.is_deleted
		) AS documents
	FROM projects pr
	JOIN organization_members om ON om.organization_id = pr.organization_id AND om.user_id = $1 AND NOT om.is_deleted
	LEFT JOIN project_members pm ON pm.project_id = pr.id AND pm.user_id = $1 AND NOT pm.is_deleted
	WHERE NOT pr.is_deleted AND (pm.id IS NOT NULL OR om.role IN ($3, $4))`

const targetColumns = `pr.id AS project_id, pr.key AS project_key, pr.name AS project_name,
	pr.description AS project_description, pr.organization_id, pr.created_by AS project_created_by,
	pr.updated_by AS project_updated_by, pr.created_at AS project_created_at, pr.updated_at AS project_updated_at,
	e.id AS environment_id, e.key AS environment_key, e.name AS environment_name,
	e.description AS environment_description, e.protected AS environment_protected, e.version AS environment_version, e.created_by AS environment_created_by,
	e.updated_by AS environment_updated_by, e.created_at AS environment_created_at, e.updated_at AS environment_updated_at`

type AccessRepository struct {
	pool *pgxpool.Pool
}

func NewAccessRepository(pool *pgxpool.Pool) *AccessRepository {
	return &AccessRepository{pool: pool}
}

func (r *AccessRepository) FindAccess(ctx context.Context, userId uint64) ([]domain.Access, error) {
	return queryAll(ctx, r.pool, toAccessDomain, accessSelect+` ORDER BY pr.id`, userId, domain.OwnerRole, domain.OWNER, domain.ADMIN)
}

func (r *AccessRepository) FindAccessPage(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.Access], error) {
	return queryPage(ctx, r.pool, toAccessDomain, func(p AccessProjection) uint64 { return p.ProjectId }, page,
		accessSelect+` AND pr.id > $5 ORDER BY pr.id LIMIT $6`,
		userId, domain.OwnerRole, domain.OWNER, domain.ADMIN,
	)
}

func (r *AccessRepository) FindProjectAccess(ctx context.Context, userId uint64, projectId uint64) (domain.Access, error) {
	return queryOne(ctx, r.pool, toAccessDomain, accessSelect+` AND pr.id = $5`, userId, domain.OwnerRole, domain.OWNER, domain.ADMIN, projectId)
}

func (r *AccessRepository) FindTarget(ctx context.Context, userId uint64, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error) {
	return queryOne(ctx, r.pool, toTargetDomain, `
		SELECT `+targetColumns+`, a.owner, a.roles, a.documents, a.policy
		FROM (`+accessSelect+` AND pr.key = $5) a
		JOIN projects pr ON pr.id = a.project_id
		LEFT JOIN environments e ON e.project_id = pr.id AND (e.id = $6 OR e.key = $7) AND NOT e.is_deleted
		WHERE ($6 = 0 AND $7 = '') OR e.id IS NOT NULL`,
		userId, domain.OwnerRole, domain.OWNER, domain.ADMIN, projectKey, environmentId, environmentKey,
	)
}

func (r *AccessRepository) FindProjectTarget(ctx context.Context, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error) {
	return queryOne(ctx, r.pool, toTargetDomain, `
		SELECT `+targetColumns+`, FALSE AS owner, '[]'::json AS roles, '[]'::jsonb AS documents, NULL::jsonb AS policy
		FROM projects pr
		LEFT JOIN environments e ON e.project_id = pr.id AND (e.id = $2 OR e.key = $3) AND NOT e.is_deleted
		WHERE pr.key = $1 AND NOT pr.is_deleted AND (($2 = 0 AND $3 = '') OR e.id IS NOT NULL)`,
		projectKey, environmentId, environmentKey,
	)
}

func (r *AccessRepository) FindOrganizationAccess(ctx context.Context, userId uint64, organizationId uint64, page domain.PageRequest) (domain.Page[domain.Access], error) {
	return queryPage(ctx, r.pool, toAccessDomain, func(p AccessProjection) uint64 { return p.ProjectId }, page,
		accessSelect+` AND pr.organization_id = $5 AND pr.id > $6 ORDER BY pr.id LIMIT $7`,
		userId, domain.OwnerRole, domain.OWNER, domain.ADMIN, organizationId,
	)
}

func (r *AccessRepository) FindMembers(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Member], error) {
	return queryPage(ctx, r.pool, toMemberDomain, func(p MemberProjection) uint64 { return p.MemberId }, page,
		memberSelect+` AND pm.id > $2 ORDER BY pm.id LIMIT $3`,
		projectId,
	)
}

func (r *AccessRepository) FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error) {
	return queryOne(ctx, r.pool, toMemberDomain, memberSelect+` AND pm.user_id = $2`, projectId, userId)
}

func (r *AccessRepository) FindProjectMember(ctx context.Context, projectId uint64, userId uint64) (domain.ProjectMember, error) {
	return queryOne(ctx, r.pool, toProjectMemberDomain, `
		SELECT `+projectMemberColumns+` FROM project_members
		WHERE project_id = $1 AND user_id = $2 AND NOT is_deleted`,
		projectId, userId,
	)
}

func (r *AccessRepository) CreateMember(ctx context.Context, member domain.ProjectMember) (domain.ProjectMember, error) {
	e := toProjectMemberEntity(member)
	return queryOne(ctx, r.pool, toProjectMemberDomain, `
		INSERT INTO project_members (project_id, user_id, policy, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+projectMemberColumns,
		e.ProjectId, e.UserId, e.Policy, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *AccessRepository) SetMemberRoles(ctx context.Context, memberId uint64, roleIds []uint64, setBy uint64, setAt time.Time) error {
	return exec(ctx, r.pool, `
		WITH removed AS (
			UPDATE member_roles SET is_deleted = TRUE, updated_by = $3
			WHERE member_id = $1 AND NOT is_deleted AND NOT (role_id = ANY(COALESCE($2::bigint[], '{}')))
		)
		INSERT INTO member_roles (member_id, role_id, is_deleted, created_by, created_at)
		SELECT $1, role_id, FALSE, $3, $4 FROM unnest($2::bigint[]) AS role_id
		ON CONFLICT (member_id, role_id) WHERE NOT is_deleted DO NOTHING`,
		memberId, roleIds, setBy, setAt,
	)
}

func (r *AccessRepository) BumpMemberVersion(ctx context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error) {
	return queryOne(ctx, r.pool, toProjectMemberDomain, `
		UPDATE project_members SET updated_by = $4, version = version + 1
		WHERE project_id = $1 AND user_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+projectMemberColumns,
		projectId, userId, version, updatedBy,
	)
}

func (r *AccessRepository) SetMemberPolicy(ctx context.Context, projectId uint64, userId uint64, version uint64, policy domain.PolicyDocument, updatedBy uint64) (domain.ProjectMember, error) {
	return queryOne(ctx, r.pool, toProjectMemberDomain, `
		UPDATE project_members SET policy = $4, updated_by = $5, version = version + 1
		WHERE project_id = $1 AND user_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+projectMemberColumns,
		projectId, userId, version, toPolicyDocumentEntity(policy), updatedBy,
	)
}

func (r *AccessRepository) RemoveMemberPolicy(ctx context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error) {
	return queryOne(ctx, r.pool, toProjectMemberDomain, `
		UPDATE project_members SET policy = NULL, updated_by = $4, version = version + 1
		WHERE project_id = $1 AND user_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+projectMemberColumns,
		projectId, userId, version, updatedBy,
	)
}

func (r *AccessRepository) FindProjectOwners(ctx context.Context, projectId uint64) ([]domain.ProjectMember, error) {
	return queryAll(ctx, r.pool, toProjectMemberDomain, `
		SELECT pm.id, pm.project_id, pm.user_id, pm.policy, pm.version, pm.is_deleted, pm.created_by, pm.updated_by,
			pm.created_at, pm.updated_at
		FROM project_members pm
		JOIN member_roles mr ON mr.member_id = pm.id AND NOT mr.is_deleted
		JOIN roles r ON r.id = mr.role_id
		WHERE pm.project_id = $1 AND NOT pm.is_deleted AND r.project_id IS NULL AND r.name = $2
		ORDER BY pm.id`,
		projectId, domain.OwnerRole,
	)
}

func (r *AccessRepository) DeleteMember(ctx context.Context, projectId uint64, userId uint64, version uint64, deletedBy uint64) error {
	_, err := queryOne(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		WITH deleted AS (
			UPDATE project_members SET is_deleted = TRUE, updated_by = $4
			WHERE project_id = $1 AND user_id = $2 AND version = $3 AND NOT is_deleted
			RETURNING id
		), roles AS (
			UPDATE member_roles SET is_deleted = TRUE, updated_by = $4
			WHERE member_id IN (SELECT id FROM deleted) AND NOT is_deleted
		)
		SELECT id FROM deleted`,
		projectId, userId, version, deletedBy,
	)
	return err
}

func (r *AccessRepository) DeleteMembershipsInOrganization(ctx context.Context, organizationId uint64, userId uint64, deletedBy uint64) ([]uint64, error) {
	return queryAll(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		WITH deleted AS (
			UPDATE project_members SET is_deleted = TRUE, updated_by = $3
			WHERE user_id = $2 AND NOT is_deleted
				AND project_id IN (SELECT id FROM projects WHERE organization_id = $1)
			RETURNING id, project_id
		), deleted_roles AS (
			UPDATE member_roles SET is_deleted = TRUE, updated_by = $3
			WHERE member_id IN (SELECT id FROM deleted) AND NOT is_deleted
		)
		SELECT project_id AS id FROM deleted ORDER BY project_id`,
		organizationId, userId, deletedBy,
	)
}

func (r *AccessRepository) DeleteProjectMembers(ctx context.Context, projectIds []uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		WITH deleted AS (
			UPDATE project_members SET is_deleted = TRUE, updated_by = $2
			WHERE project_id = ANY($1::bigint[]) AND NOT is_deleted
			RETURNING id
		)
		UPDATE member_roles SET is_deleted = TRUE, updated_by = $2
		WHERE member_id IN (SELECT id FROM deleted) AND NOT is_deleted`,
		projectIds, deletedBy,
	)
}

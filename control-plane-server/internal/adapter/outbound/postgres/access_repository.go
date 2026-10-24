package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const userSubjectRoleColumns = `id, user_id, role_id, subject_id, subject_type, is_deleted, created_by, updated_by,
	created_at, updated_at`

const userPermissionOverrideColumns = `id, user_id, permission_id, effect, subject_type, subject_id, is_deleted, created_by,
	updated_by, created_at, updated_at`

const memberSelect = `
	SELECT u.id AS user_id, u.name, u.email, u.image, r.name AS role, usr.created_at AS joined_at,
		(
			SELECT COALESCE(json_agg(json_build_object('permission_id', p.id, 'permission', p.name, 'effect', o.effect)
				ORDER BY p.name), '[]')
			FROM user_permission_overrides o
			JOIN permissions p ON p.id = o.permission_id AND NOT p.is_deleted
			WHERE o.user_id = usr.user_id AND o.subject_type = usr.subject_type AND o.subject_id = usr.subject_id
				AND NOT o.is_deleted
		) AS overrides
	FROM user_subject_roles usr
	JOIN users u ON u.id = usr.user_id
	JOIN roles r ON r.id = usr.role_id AND NOT r.is_deleted
	WHERE usr.subject_type = $1 AND usr.subject_id = $2 AND NOT usr.is_deleted`

const projectSubjects = `
			SELECT $3::varchar, $4::bigint
			UNION ALL
			SELECT $5::varchar, id FROM environments WHERE project_id = $4 AND NOT is_deleted`

type AccessRepository struct {
	pool *pgxpool.Pool
}

func NewAccessRepository(pool *pgxpool.Pool) *AccessRepository {
	return &AccessRepository{pool: pool}
}

func (r *AccessRepository) FindGrants(ctx context.Context, userId uint64, projectId uint64, environmentId uint64) ([]domain.Grant, error) {
	return queryAll(ctx, r.pool, toGrantDomain, `
		WITH subjects (subject_type, subject_id) AS (
			SELECT $2::varchar, $3::bigint
			UNION ALL
			SELECT $4::varchar, id FROM environments WHERE id = $5 AND project_id = $3 AND NOT is_deleted
		)
		SELECT s.subject_type, r.name AS role, COALESCE(p.name, '') AS permission, $6::varchar AS effect, FALSE AS is_override
		FROM subjects s
		JOIN user_subject_roles usr ON usr.subject_type = s.subject_type AND usr.subject_id = s.subject_id
			AND usr.user_id = $1 AND NOT usr.is_deleted
		JOIN roles r ON r.id = usr.role_id AND NOT r.is_deleted
		LEFT JOIN role_permissions rp ON rp.role_id = r.id AND NOT rp.is_deleted
		LEFT JOIN permissions p ON p.id = rp.permission_id AND NOT p.is_deleted
		UNION ALL
		SELECT s.subject_type, '', p.name, o.effect, TRUE
		FROM subjects s
		JOIN user_permission_overrides o ON o.subject_type = s.subject_type AND o.subject_id = s.subject_id
			AND o.user_id = $1 AND NOT o.is_deleted
		JOIN permissions p ON p.id = o.permission_id AND NOT p.is_deleted`,
		userId, domain.PROJECT, projectId, domain.ENVIRONMENT, environmentId, domain.ALLOW,
	)
}

func (r *AccessRepository) FindProjectGrants(ctx context.Context, userId uint64) (map[uint64][]domain.Grant, error) {
	rows, err := queryAll(ctx, r.pool, func(p ProjectGrantProjection) ProjectGrantProjection { return p }, `
		SELECT usr.subject_id AS project_id, usr.subject_type, r.name AS role, COALESCE(p.name, '') AS permission,
			$3::varchar AS effect, FALSE AS is_override
		FROM user_subject_roles usr
		JOIN projects pr ON pr.id = usr.subject_id AND NOT pr.is_deleted
		JOIN roles r ON r.id = usr.role_id AND NOT r.is_deleted
		LEFT JOIN role_permissions rp ON rp.role_id = r.id AND NOT rp.is_deleted
		LEFT JOIN permissions p ON p.id = rp.permission_id AND NOT p.is_deleted
		WHERE usr.user_id = $1 AND usr.subject_type = $2 AND NOT usr.is_deleted
		UNION ALL
		SELECT o.subject_id, o.subject_type, '', p.name, o.effect, TRUE
		FROM user_permission_overrides o
		JOIN permissions p ON p.id = o.permission_id AND NOT p.is_deleted
		WHERE o.user_id = $1 AND o.subject_type = $2 AND NOT o.is_deleted`,
		userId, domain.PROJECT, domain.ALLOW,
	)
	if err != nil {
		return nil, err
	}

	grants := map[uint64][]domain.Grant{}
	for _, row := range rows {
		grants[row.ProjectId] = append(grants[row.ProjectId], toGrantDomain(row.GrantProjection))
	}
	return grants, nil
}

func (r *AccessRepository) FindRole(ctx context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64) (domain.UserSubjectRole, error) {
	return queryOne(ctx, r.pool, toUserSubjectRoleDomain, `
		SELECT `+userSubjectRoleColumns+` FROM user_subject_roles
		WHERE user_id = $1 AND subject_type = $2 AND subject_id = $3 AND NOT is_deleted`,
		userId, subjectType, subjectId,
	)
}

func (r *AccessRepository) AssignRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error) {
	e := toUserSubjectRoleEntity(role)
	return queryOne(ctx, r.pool, toUserSubjectRoleDomain, `
		INSERT INTO user_subject_roles (user_id, role_id, subject_id, subject_type, is_deleted, created_by,
			created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+userSubjectRoleColumns,
		e.UserId, e.RoleId, e.SubjectId, e.SubjectType, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *AccessRepository) UpdateRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error) {
	e := toUserSubjectRoleEntity(role)
	return queryOne(ctx, r.pool, toUserSubjectRoleDomain, `
		UPDATE user_subject_roles SET role_id = $4, updated_by = $5
		WHERE user_id = $1 AND subject_type = $2 AND subject_id = $3 AND NOT is_deleted
		RETURNING `+userSubjectRoleColumns,
		e.UserId, e.SubjectType, e.SubjectId, e.RoleId, e.UpdatedBy,
	)
}

func (r *AccessRepository) LockProjectOwners(ctx context.Context, projectId uint64) ([]domain.UserSubjectRole, error) {
	return queryAll(ctx, r.pool, toUserSubjectRoleDomain, `
		SELECT `+userSubjectRoleColumns+` FROM user_subject_roles
		WHERE subject_type = $1 AND subject_id = $2 AND NOT is_deleted
			AND role_id IN (SELECT id FROM roles WHERE name = $3)
		FOR UPDATE`,
		domain.PROJECT, projectId, domain.OwnerRole,
	)
}

func (r *AccessRepository) FindMembers(ctx context.Context, projectId uint64) ([]domain.Member, error) {
	return queryAll(ctx, r.pool, toMemberDomain, memberSelect+`
		ORDER BY usr.id`,
		domain.PROJECT, projectId,
	)
}

func (r *AccessRepository) FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error) {
	return queryOne(ctx, r.pool, toMemberDomain, memberSelect+`
		AND usr.user_id = $3`,
		domain.PROJECT, projectId, userId,
	)
}

func (r *AccessRepository) SetOverride(ctx context.Context, override domain.UserPermissionOverride) (domain.UserPermissionOverride, error) {
	e := toUserPermissionOverrideEntity(override)
	return queryOne(ctx, r.pool, toUserPermissionOverrideDomain, `
		INSERT INTO user_permission_overrides (user_id, permission_id, effect, subject_type, subject_id, is_deleted,
			created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id, subject_type, subject_id, permission_id) WHERE NOT is_deleted
		DO UPDATE SET effect = EXCLUDED.effect, updated_by = EXCLUDED.created_by
		RETURNING `+userPermissionOverrideColumns,
		e.UserId, e.PermissionId, e.Effect, e.SubjectType, e.SubjectId, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *AccessRepository) DeleteOverrides(ctx context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64, permissionIds []uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE user_permission_overrides SET is_deleted = TRUE, updated_by = $5
		WHERE user_id = $1 AND subject_type = $2 AND subject_id = $3 AND permission_id = ANY($4::bigint[])
			AND NOT is_deleted`,
		userId, subjectType, subjectId, permissionIds, deletedBy,
	)
}

func (r *AccessRepository) DeleteMemberAccess(ctx context.Context, projectId uint64, userId uint64, deletedBy uint64) error {
	return r.deleteAccess(ctx, projectSubjects, deletedBy, userId, domain.PROJECT, projectId, domain.ENVIRONMENT)
}

func (r *AccessRepository) DeleteProjectAccess(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return r.deleteAccess(ctx, projectSubjects, deletedBy, 0, domain.PROJECT, projectId, domain.ENVIRONMENT)
}

func (r *AccessRepository) DeleteEnvironmentAccess(ctx context.Context, environmentId uint64, deletedBy uint64) error {
	return r.deleteAccess(ctx, `SELECT $3::varchar, $4::bigint`, deletedBy, 0, domain.ENVIRONMENT, environmentId)
}

func (r *AccessRepository) deleteAccess(ctx context.Context, subjects string, args ...any) error {
	return exec(ctx, r.pool, `
		WITH subjects (subject_type, subject_id) AS (`+subjects+`),
		deleted_roles AS (
			UPDATE user_subject_roles r SET is_deleted = TRUE, updated_by = $1
			FROM subjects s
			WHERE r.subject_type = s.subject_type AND r.subject_id = s.subject_id
				AND ($2::bigint = 0 OR r.user_id = $2) AND NOT r.is_deleted
		)
		UPDATE user_permission_overrides o SET is_deleted = TRUE, updated_by = $1
		FROM subjects s
		WHERE o.subject_type = s.subject_type AND o.subject_id = s.subject_id
			AND ($2::bigint = 0 OR o.user_id = $2) AND NOT o.is_deleted`,
		args...,
	)
}

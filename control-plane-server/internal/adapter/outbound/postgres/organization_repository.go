package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const organizationColumns = `id, key, name, is_deleted, created_by, updated_by, created_at, updated_at`

const organizationMemberColumns = `id, organization_id, user_id, role, is_deleted, created_by, updated_by, created_at,
	updated_at`

const organizationMemberSelect = `
	SELECT om.id AS member_id, u.id AS user_id, u.name, u.email, u.image, om.role, om.created_at AS joined_at
	FROM organization_members om
	JOIN users u ON u.id = om.user_id
	WHERE om.organization_id = $1 AND NOT om.is_deleted`

type OrganizationRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{pool: pool}
}

func (r *OrganizationRepository) Create(ctx context.Context, organization domain.Organization) (domain.Organization, error) {
	e := toOrganizationEntity(organization)
	return queryOne(ctx, r.pool, toOrganizationDomain, `
		INSERT INTO organizations (key, name, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+organizationColumns,
		e.Key, e.Name, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *OrganizationRepository) FindById(ctx context.Context, id uint64) (domain.Organization, error) {
	return queryOne(ctx, r.pool, toOrganizationDomain, `SELECT `+organizationColumns+` FROM organizations WHERE id = $1 AND NOT is_deleted`, id)
}

func (r *OrganizationRepository) FindByKey(ctx context.Context, key string) (domain.Organization, error) {
	return queryOne(ctx, r.pool, toOrganizationDomain, `SELECT `+organizationColumns+` FROM organizations WHERE key = $1 AND NOT is_deleted`, key)
}

func (r *OrganizationRepository) FindByUser(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.OrganizationWithRole], error) {
	return queryPage(ctx, r.pool, toOrganizationWithRoleDomain, func(p OrganizationWithRoleProjection) uint64 { return p.MemberId }, page, `
		SELECT om.id AS member_id, o.id, o.key, o.name, om.role, o.created_at, o.updated_at
		FROM organizations o
		JOIN organization_members om ON om.organization_id = o.id AND om.user_id = $1 AND NOT om.is_deleted
		WHERE om.id > $2 AND NOT o.is_deleted
		ORDER BY om.id
		LIMIT $3`,
		userId,
	)
}

func (r *OrganizationRepository) FindSoleOwnedByUser(ctx context.Context, userId uint64) ([]domain.OrganizationWithCounts, error) {
	return queryAll(ctx, r.pool, toOrganizationWithCountsDomain, `
		SELECT o.id, o.key, o.name,
			(SELECT count(*) FROM organization_members m WHERE m.organization_id = o.id AND NOT m.is_deleted) AS member_count,
			(SELECT count(*) FROM projects p WHERE p.organization_id = o.id AND NOT p.is_deleted) AS project_count
		FROM organization_members om
		JOIN organizations o ON o.id = om.organization_id AND NOT o.is_deleted
		WHERE om.user_id = $1 AND om.role = $2 AND NOT om.is_deleted
			AND NOT EXISTS (
				SELECT 1 FROM organization_members other
				WHERE other.organization_id = om.organization_id AND other.role = $2 AND other.user_id <> $1
					AND NOT other.is_deleted
			)
		ORDER BY om.id`,
		userId, domain.OWNER,
	)
}

func (r *OrganizationRepository) Update(ctx context.Context, organization domain.Organization) (domain.Organization, error) {
	e := toOrganizationEntity(organization)
	return queryOne(ctx, r.pool, toOrganizationDomain, `
		UPDATE organizations SET name = $2, updated_by = $3
		WHERE id = $1 AND NOT is_deleted
		RETURNING `+organizationColumns,
		e.Id, e.Name, e.UpdatedBy,
	)
}

func (r *OrganizationRepository) Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Organization, error) {
	return queryOne(ctx, r.pool, toOrganizationDomain, `
		UPDATE organizations SET is_deleted = TRUE, updated_by = $2
		WHERE id = $1 AND NOT is_deleted
		RETURNING `+organizationColumns,
		id, deletedBy,
	)
}

func (r *OrganizationRepository) CreateMember(ctx context.Context, member domain.OrganizationMember) error {
	e := toOrganizationMemberEntity(member)
	return exec(ctx, r.pool, `
		INSERT INTO organization_members (organization_id, user_id, role, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		e.OrganizationId, e.UserId, e.Role, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *OrganizationRepository) CreateMemberIfAbsent(ctx context.Context, member domain.OrganizationMember) (bool, error) {
	e := toOrganizationMemberEntity(member)
	ids, err := queryAll(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		INSERT INTO organization_members (organization_id, user_id, role, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (organization_id, user_id) WHERE NOT is_deleted DO NOTHING
		RETURNING id`,
		e.OrganizationId, e.UserId, e.Role, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
	return len(ids) > 0, err
}

func (r *OrganizationRepository) FindMember(ctx context.Context, organizationId uint64, userId uint64) (domain.OrganizationMember, error) {
	return queryOne(ctx, r.pool, toOrganizationMemberDomain, `
		SELECT `+organizationMemberColumns+` FROM organization_members
		WHERE organization_id = $1 AND user_id = $2 AND NOT is_deleted`,
		organizationId, userId,
	)
}

func (r *OrganizationRepository) FindMembers(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.OrganizationMemberWithUser], error) {
	return queryPage(ctx, r.pool, toOrganizationMemberWithUserDomain, func(p OrganizationMemberWithUserProjection) uint64 { return p.MemberId }, page,
		organizationMemberSelect+` AND om.id > $2 ORDER BY om.id LIMIT $3`,
		organizationId,
	)
}

func (r *OrganizationRepository) FindMembershipsByUser(ctx context.Context, userId uint64) ([]domain.OrganizationMember, error) {
	return queryAll(ctx, r.pool, toOrganizationMemberDomain, `
		SELECT `+organizationMemberColumns+` FROM organization_members
		WHERE user_id = $1 AND NOT is_deleted
		ORDER BY id`,
		userId,
	)
}

func (r *OrganizationRepository) LockOwners(ctx context.Context, organizationId uint64) ([]domain.OrganizationMember, error) {
	return queryAll(ctx, r.pool, toOrganizationMemberDomain, `
		SELECT `+organizationMemberColumns+` FROM organization_members
		WHERE organization_id = $1 AND role = $2 AND NOT is_deleted
		FOR UPDATE`,
		organizationId, domain.OWNER,
	)
}

func (r *OrganizationRepository) LockOwnersByUser(ctx context.Context, userId uint64) ([]domain.OrganizationMember, error) {
	return queryAll(ctx, r.pool, toOrganizationMemberDomain, `
		SELECT `+organizationMemberColumns+` FROM organization_members
		WHERE role = $2 AND NOT is_deleted
			AND organization_id IN (
				SELECT organization_id FROM organization_members
				WHERE user_id = $1 AND role = $2 AND NOT is_deleted
			)
		ORDER BY organization_id, id
		FOR UPDATE`,
		userId, domain.OWNER,
	)
}

func (r *OrganizationRepository) SetMemberRole(ctx context.Context, organizationId uint64, userId uint64, current domain.OrganizationRole, role domain.OrganizationRole, updatedBy uint64) (domain.OrganizationMemberWithUser, error) {
	return queryOne(ctx, r.pool, toOrganizationMemberWithUserDomain, `
		WITH om AS (
			UPDATE organization_members SET role = $4, updated_by = $5
			WHERE organization_id = $1 AND user_id = $2 AND role = $3 AND NOT is_deleted
			RETURNING id, user_id, role, created_at
		)
		SELECT om.id AS member_id, u.id AS user_id, u.name, u.email, u.image, om.role, om.created_at AS joined_at
		FROM om
		JOIN users u ON u.id = om.user_id`,
		organizationId, userId, current, role, updatedBy,
	)
}

func (r *OrganizationRepository) DeleteMember(ctx context.Context, organizationId uint64, userId uint64, role domain.OrganizationRole, deletedBy uint64) (domain.OrganizationMemberWithUser, error) {
	return queryOne(ctx, r.pool, toOrganizationMemberWithUserDomain, `
		WITH om AS (
			UPDATE organization_members SET is_deleted = TRUE, updated_by = $4
			WHERE organization_id = $1 AND user_id = $2 AND role = $3 AND NOT is_deleted
			RETURNING id, user_id, role, created_at
		)
		SELECT om.id AS member_id, u.id AS user_id, u.name, u.email, u.image, om.role, om.created_at AS joined_at
		FROM om
		JOIN users u ON u.id = om.user_id`,
		organizationId, userId, role, deletedBy,
	)
}

func (r *OrganizationRepository) DeleteMembers(ctx context.Context, organizationId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE organization_members SET is_deleted = TRUE, updated_by = $2
		WHERE organization_id = $1 AND NOT is_deleted`,
		organizationId, deletedBy,
	)
}

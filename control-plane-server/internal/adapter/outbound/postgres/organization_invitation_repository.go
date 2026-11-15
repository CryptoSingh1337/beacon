package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const organizationInvitationColumns = `id, organization_id, email, role, token_hash, expires_at, accepted_at, is_deleted,
	created_by, updated_by, created_at, updated_at`

const pendingOrganizationInvitationSelect = `
	SELECT i.id, i.organization_id, o.name AS organization, i.email, i.role, u.name AS invited_by,
		u.email AS invited_by_email, i.expires_at, i.created_at
	FROM pending i
	JOIN organizations o ON o.id = i.organization_id
	JOIN users u ON u.id = i.created_by`

type OrganizationInvitationRepository struct {
	pool *pgxpool.Pool
}

func NewOrganizationInvitationRepository(pool *pgxpool.Pool) *OrganizationInvitationRepository {
	return &OrganizationInvitationRepository{pool: pool}
}

func (r *OrganizationInvitationRepository) Create(ctx context.Context, invitation domain.OrganizationInvitation) (domain.PendingOrganizationInvitation, error) {
	e := toOrganizationInvitationEntity(invitation)
	return queryOne(ctx, r.pool, toPendingOrganizationInvitationDomain, `
		WITH pending AS (
			INSERT INTO organization_invitations (organization_id, email, role, token_hash, expires_at, is_deleted,
				created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING `+organizationInvitationColumns+`
		)`+pendingOrganizationInvitationSelect,
		e.OrganizationId, e.Email, e.Role, e.TokenHash, e.ExpiresAt, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *OrganizationInvitationRepository) FindPendingByOrganization(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.PendingOrganizationInvitation], error) {
	return queryPage(ctx, r.pool, toPendingOrganizationInvitationDomain, func(p PendingOrganizationInvitationProjection) uint64 { return p.Id }, page, `
		WITH pending AS (
			SELECT `+organizationInvitationColumns+` FROM organization_invitations
			WHERE organization_id = $1 AND id > $2 AND accepted_at IS NULL AND NOT is_deleted
			ORDER BY id
			LIMIT $3
		)`+pendingOrganizationInvitationSelect+`
		ORDER BY i.id`,
		organizationId,
	)
}

func (r *OrganizationInvitationRepository) FindPendingByTokenHash(ctx context.Context, tokenHash string) (domain.OrganizationInvitation, error) {
	return queryOne(ctx, r.pool, toOrganizationInvitationDomain, `
		SELECT `+organizationInvitationColumns+` FROM organization_invitations
		WHERE token_hash = $1 AND accepted_at IS NULL AND NOT is_deleted`,
		tokenHash,
	)
}

func (r *OrganizationInvitationRepository) CountSentBy(ctx context.Context, userId uint64, since time.Time) (int, error) {
	return queryOne(ctx, r.pool, func(p CountProjection) int { return p.Count }, `
		SELECT count(*)::integer AS count FROM organization_invitations WHERE created_by = $1 AND created_at > $2`,
		userId, since,
	)
}

func (r *OrganizationInvitationRepository) CountSentTo(ctx context.Context, email string, since time.Time) (int, error) {
	return queryOne(ctx, r.pool, func(p CountProjection) int { return p.Count }, `
		SELECT count(*)::integer AS count FROM organization_invitations WHERE lower(email) = lower($1) AND created_at > $2`,
		email, since,
	)
}

func (r *OrganizationInvitationRepository) Accept(ctx context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.OrganizationInvitation, error) {
	return queryOne(ctx, r.pool, toOrganizationInvitationDomain, `
		UPDATE organization_invitations SET accepted_at = $3, updated_by = $2
		WHERE id = $1 AND accepted_at IS NULL AND NOT is_deleted
		RETURNING `+organizationInvitationColumns,
		id, acceptedBy, acceptedAt,
	)
}

func (r *OrganizationInvitationRepository) Delete(ctx context.Context, organizationId uint64, id uint64, deletedBy uint64) (domain.OrganizationInvitation, error) {
	return queryOne(ctx, r.pool, toOrganizationInvitationDomain, `
		UPDATE organization_invitations SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND organization_id = $2 AND accepted_at IS NULL AND NOT is_deleted
		RETURNING `+organizationInvitationColumns,
		id, organizationId, deletedBy,
	)
}

func (r *OrganizationInvitationRepository) DeletePendingByEmail(ctx context.Context, organizationId uint64, email string, deletedBy uint64) ([]uint64, error) {
	return queryAll(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		UPDATE organization_invitations SET is_deleted = TRUE, updated_by = $3
		WHERE organization_id = $1 AND lower(email) = lower($2) AND accepted_at IS NULL AND NOT is_deleted
		RETURNING id`,
		organizationId, email, deletedBy,
	)
}

func (r *OrganizationInvitationRepository) DeleteByOrganization(ctx context.Context, organizationId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE organization_invitations SET is_deleted = TRUE, updated_by = $2
		WHERE organization_id = $1 AND accepted_at IS NULL AND NOT is_deleted`,
		organizationId, deletedBy,
	)
}

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const invitationColumns = `id, project_id, email, role_id, token_hash, expires_at, accepted_at, is_deleted, created_by,
	updated_by, created_at, updated_at`

const pendingInvitationSelect = `
	SELECT i.id, i.project_id, p.name AS project, i.email, i.role_id, r.name AS role, u.name AS invited_by, i.expires_at,
		i.created_at
	FROM pending i
	JOIN projects p ON p.id = i.project_id
	JOIN roles r ON r.id = i.role_id
	JOIN users u ON u.id = i.created_by`

type InvitationRepository struct {
	pool *pgxpool.Pool
}

func NewInvitationRepository(pool *pgxpool.Pool) *InvitationRepository {
	return &InvitationRepository{pool: pool}
}

func (r *InvitationRepository) Create(ctx context.Context, invitation domain.Invitation) (domain.PendingInvitation, error) {
	e := toInvitationEntity(invitation)
	return queryOne(ctx, r.pool, toPendingInvitationDomain, `
		WITH pending AS (
			INSERT INTO invitations (project_id, email, role_id, token_hash, expires_at, is_deleted, created_by,
				created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING `+invitationColumns+`
		)`+pendingInvitationSelect,
		e.ProjectId, e.Email, e.RoleId, e.TokenHash, e.ExpiresAt, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *InvitationRepository) FindPendingByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.PendingInvitation], error) {
	return queryPage(ctx, r.pool, toPendingInvitationDomain, func(p PendingInvitationProjection) uint64 { return p.Id }, page, `
		WITH pending AS (
			SELECT `+invitationColumns+` FROM invitations
			WHERE project_id = $1 AND id > $2 AND accepted_at IS NULL AND NOT is_deleted
			ORDER BY id
			LIMIT $3
		)`+pendingInvitationSelect+`
		ORDER BY i.id`,
		projectId,
	)
}

func (r *InvitationRepository) FindPendingByTokenHash(ctx context.Context, tokenHash string) (domain.Invitation, error) {
	return queryOne(ctx, r.pool, toInvitationDomain, `
		SELECT `+invitationColumns+` FROM invitations
		WHERE token_hash = $1 AND accepted_at IS NULL AND NOT is_deleted`,
		tokenHash,
	)
}

func (r *InvitationRepository) CountSentBy(ctx context.Context, userId uint64, since time.Time) (int, error) {
	return queryOne(ctx, r.pool, func(p CountProjection) int { return p.Count }, `
		SELECT ((SELECT count(*) FROM invitations WHERE created_by = $1 AND created_at > $2)
			+ (SELECT count(*) FROM organization_invitations WHERE created_by = $1 AND created_at > $2))::integer AS count`,
		userId, since,
	)
}

func (r *InvitationRepository) CountSentTo(ctx context.Context, email string, since time.Time) (int, error) {
	return queryOne(ctx, r.pool, func(p CountProjection) int { return p.Count }, `
		SELECT ((SELECT count(*) FROM invitations WHERE lower(email) = lower($1) AND created_at > $2)
			+ (SELECT count(*) FROM organization_invitations WHERE lower(email) = lower($1) AND created_at > $2))::integer AS count`,
		email, since,
	)
}

func (r *InvitationRepository) Accept(ctx context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.Invitation, error) {
	return queryOne(ctx, r.pool, toInvitationDomain, `
		UPDATE invitations SET accepted_at = $3, updated_by = $2
		WHERE id = $1 AND accepted_at IS NULL AND NOT is_deleted
		RETURNING `+invitationColumns,
		id, acceptedBy, acceptedAt,
	)
}

func (r *InvitationRepository) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Invitation, error) {
	return queryOne(ctx, r.pool, toInvitationDomain, `
		UPDATE invitations SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND project_id = $2 AND accepted_at IS NULL AND NOT is_deleted
		RETURNING `+invitationColumns,
		id, projectId, deletedBy,
	)
}

func (r *InvitationRepository) DeletePendingByEmail(ctx context.Context, projectId uint64, email string, deletedBy uint64) ([]uint64, error) {
	return queryAll(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		UPDATE invitations SET is_deleted = TRUE, updated_by = $3
		WHERE project_id = $1 AND lower(email) = lower($2) AND accepted_at IS NULL AND NOT is_deleted
		RETURNING id`,
		projectId, email, deletedBy,
	)
}

func (r *InvitationRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE invitations SET is_deleted = TRUE, updated_by = $2
		WHERE project_id = $1 AND accepted_at IS NULL AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

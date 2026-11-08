package postgres

import (
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type AuditEventRepository struct {
	pool *pgxpool.Pool
}

func NewAuditEventRepository(pool *pgxpool.Pool) *AuditEventRepository {
	return &AuditEventRepository{pool: pool}
}

func (r *AuditEventRepository) Create(ctx context.Context, event domain.AuditEvent) error {
	e := toAuditEventEntity(event)
	return exec(ctx, r.pool, `
		INSERT INTO audit_events (organization_id, project_id, environment_id, type, target_id, target_name, api_key_id,
			mcp_id, mcp_name, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		e.OrganizationId, e.ProjectId, e.EnvironmentId, e.Type, e.TargetId, e.TargetName, e.ApiKeyId, e.McpId, e.McpName,
		e.CreatedBy,
	)
}

func (r *AuditEventRepository) FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
	if page.Cursor == 0 {
		page.Cursor = math.MaxInt64
	}
	return queryPage(ctx, r.pool, toAuditEventWithActorDomain, func(p AuditEventWithActorProjection) uint64 { return p.Id }, page, `
		SELECT a.id, a.type, a.target_id, a.target_name, a.mcp_id, a.mcp_name,
		       u.id AS actor_id, u.name AS actor_name, u.email AS actor_email, u.image AS actor_image,
		       k.id AS api_key_id, k.name AS api_key_name,
		       e.id AS environment_id, e.key AS environment_key, e.name AS environment_name, a.created_at
		FROM audit_events a
		JOIN users u ON u.id = a.created_by
		LEFT JOIN api_keys k ON k.id = a.api_key_id
		LEFT JOIN environments e ON e.id = a.environment_id
		WHERE a.project_id = $1 AND a.id < $2::bigint
		ORDER BY a.id DESC
		LIMIT $3`,
		projectId,
	)
}

func (r *AuditEventRepository) FindByOrganization(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
	if page.Cursor == 0 {
		page.Cursor = math.MaxInt64
	}
	return queryPage(ctx, r.pool, toAuditEventWithActorDomain, func(p AuditEventWithActorProjection) uint64 { return p.Id }, page, `
		SELECT a.id, a.type, a.target_id, a.target_name, a.mcp_id, a.mcp_name,
		       u.id AS actor_id, u.name AS actor_name, u.email AS actor_email, u.image AS actor_image,
		       k.id AS api_key_id, k.name AS api_key_name,
		       e.id AS environment_id, e.key AS environment_key, e.name AS environment_name, a.created_at
		FROM audit_events a
		JOIN users u ON u.id = a.created_by
		LEFT JOIN api_keys k ON k.id = a.api_key_id
		LEFT JOIN environments e ON e.id = a.environment_id
		WHERE a.organization_id = $1 AND a.id < $2::bigint
		ORDER BY a.id DESC
		LIMIT $3`,
		organizationId,
	)
}

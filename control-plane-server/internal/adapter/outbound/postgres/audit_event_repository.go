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

func (r *AuditEventRepository) Create(ctx context.Context, events []domain.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}
	var organizationIds, projectIds, environmentIds, apiKeyIds, mcpIds []*uint64
	var types, targetNames []string
	var mcpNames []*string
	var targetIds, createdBy []uint64
	for _, event := range events {
		e := toAuditEventEntity(event)
		organizationIds, projectIds, environmentIds = append(organizationIds, e.OrganizationId), append(projectIds, e.ProjectId), append(environmentIds, e.EnvironmentId)
		types, targetIds, targetNames = append(types, string(e.Type)), append(targetIds, e.TargetId), append(targetNames, e.TargetName)
		apiKeyIds, mcpIds, mcpNames = append(apiKeyIds, e.ApiKeyId), append(mcpIds, e.McpId), append(mcpNames, e.McpName)
		createdBy = append(createdBy, e.CreatedBy)
	}
	return exec(ctx, r.pool, `
		INSERT INTO audit_events (organization_id, project_id, environment_id, type, target_id, target_name, api_key_id,
			mcp_id, mcp_name, created_by)
		SELECT organization_id, project_id, environment_id, type, target_id, target_name, api_key_id, mcp_id, mcp_name,
			created_by
		FROM unnest($1::bigint[], $2::bigint[], $3::bigint[], $4::text[], $5::bigint[], $6::text[], $7::bigint[],
			$8::bigint[], $9::text[], $10::bigint[])
			WITH ORDINALITY AS e (organization_id, project_id, environment_id, type, target_id, target_name, api_key_id,
				mcp_id, mcp_name, created_by, position)
		ORDER BY position`,
		organizationIds, projectIds, environmentIds, types, targetIds, targetNames, apiKeyIds, mcpIds, mcpNames, createdBy,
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

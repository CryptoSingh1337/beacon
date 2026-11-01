package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const flagColumns = `id, environment_id, key, name, description, type, enabled, rules, starts_at, ends_at,
	last_evaluated_at, version, is_deleted, created_by, updated_by, created_at, updated_at`

type FlagRepository struct {
	pool *pgxpool.Pool
}

func NewFlagRepository(pool *pgxpool.Pool) *FlagRepository {
	return &FlagRepository{pool: pool}
}

func (r *FlagRepository) Create(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	e := toFlagEntity(flag)
	return queryOne(ctx, r.pool, toFlagDomain, `
		INSERT INTO flags (environment_id, key, name, description, type, enabled, rules, starts_at, ends_at, version,
			is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING `+flagColumns,
		e.EnvironmentId, e.Key, e.Name, e.Description, e.Type, e.Enabled, e.Rules, e.StartsAt, e.EndsAt, e.Version,
		e.IsDeleted, e.CreatedBy, e.CreatedAt,
	)
}

func (r *FlagRepository) FindByEnvironment(ctx context.Context, environmentId uint64, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = $1 AND id > $2 AND NOT is_deleted
		ORDER BY id
		LIMIT $3`,
		environmentId,
	)
}

func (r *FlagRepository) FindById(ctx context.Context, environmentId uint64, id uint64) (domain.Flag, error) {
	return queryOne(ctx, r.pool, toFlagDomain, `
		SELECT `+flagColumns+` FROM flags
		WHERE id = $1 AND environment_id = $2 AND NOT is_deleted`,
		id, environmentId,
	)
}

func (r *FlagRepository) FindByRuleText(ctx context.Context, environmentIds []uint64, text string, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = ANY($1::bigint[]) AND NOT is_deleted
			AND EXISTS (SELECT 1 FROM jsonb_array_elements(rules) rule WHERE strpos(rule ->> 'expression', $2) > 0)
			AND id > $3
		ORDER BY id
		LIMIT $4`,
		environmentIds, text,
	)
}

func (r *FlagRepository) Update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	e := toFlagEntity(flag)
	return queryOne(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET name = $4, description = $5, rules = $6, starts_at = $7, ends_at = $8, updated_by = $9,
			version = version + 1
		WHERE id = $1 AND environment_id = $2 AND version = $3 AND NOT is_deleted
		RETURNING `+flagColumns,
		e.Id, e.EnvironmentId, e.Version, e.Name, e.Description, e.Rules, e.StartsAt, e.EndsAt, e.UpdatedBy,
	)
}

func (r *FlagRepository) Toggle(ctx context.Context, environmentId uint64, id uint64, enabled bool, updatedBy uint64) (domain.Flag, error) {
	return queryOne(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET enabled = $3, updated_by = $4
		WHERE id = $1 AND environment_id = $2 AND NOT is_deleted
		RETURNING `+flagColumns,
		id, environmentId, enabled, updatedBy,
	)
}

func (r *FlagRepository) Delete(ctx context.Context, environmentId uint64, id uint64, deletedBy uint64) (domain.Flag, error) {
	return queryOne(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET is_deleted = TRUE, updated_by = $3
		WHERE id = $1 AND environment_id = $2 AND NOT is_deleted
		RETURNING `+flagColumns,
		id, environmentId, deletedBy,
	)
}

func (r *FlagRepository) DeleteByEnvironment(ctx context.Context, environmentId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE flags SET is_deleted = TRUE, updated_by = $2
		WHERE environment_id = $1 AND NOT is_deleted`,
		environmentId, deletedBy,
	)
}

func (r *FlagRepository) DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE flags SET is_deleted = TRUE, updated_by = $2
		WHERE environment_id IN (SELECT id FROM environments WHERE project_id = $1 AND NOT is_deleted) AND NOT is_deleted`,
		projectId, deletedBy,
	)
}

package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const flagColumns = `id, environment_id, key, name, description, type, enabled, tags, temporary, rules, rollout,
	segment_keys, attribute_paths, starts_at, ends_at, archived_at, last_evaluated_at, version, is_deleted, created_by,
	updated_by, created_at, updated_at`

type FlagRepository struct {
	pool *pgxpool.Pool
}

func NewFlagRepository(pool *pgxpool.Pool) *FlagRepository {
	return &FlagRepository{pool: pool}
}

func (r *FlagRepository) Create(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	e := toFlagEntity(flag)
	return queryOne(ctx, r.pool, toFlagDomain, `
		INSERT INTO flags (environment_id, key, name, description, type, enabled, tags, temporary, rules, rollout,
			segment_keys, attribute_paths, starts_at, ends_at, version, is_deleted, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING `+flagColumns,
		e.EnvironmentId, e.Key, e.Name, e.Description, e.Type, e.Enabled, e.Tags, e.Temporary, e.Rules, e.Rollout,
		e.SegmentKeys, e.AttributePaths, e.StartsAt, e.EndsAt, e.Version, e.IsDeleted, e.CreatedBy, e.CreatedAt,
	)
}

func (r *FlagRepository) FindByEnvironment(ctx context.Context, environmentId uint64, filter domain.FlagFilter, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	tags := filter.Tags
	if tags == nil {
		tags = []string{}
	}
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = $1 AND NOT is_deleted AND (archived_at IS NOT NULL) = $2
			AND ($3 = '' OR strpos(lower(key), lower($3)) > 0 OR strpos(lower(name), lower($3)) > 0)
			AND tags @> $4::jsonb
			AND id > $5
		ORDER BY id
		LIMIT $6`,
		environmentId, filter.Archived, filter.Search, tags,
	)
}

func (r *FlagRepository) FindTags(ctx context.Context, environmentId uint64) ([]string, error) {
	return queryAll(ctx, r.pool, func(p FlagTagProjection) string { return p.Tag }, `
		SELECT DISTINCT tag COLLATE "C" AS tag FROM flags, jsonb_array_elements_text(tags) AS tag
		WHERE environment_id = $1 AND NOT is_deleted
		ORDER BY tag`,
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

func (r *FlagRepository) FindByKeys(ctx context.Context, environmentId uint64, keys []string) ([]domain.Flag, error) {
	return queryAll(ctx, r.pool, toFlagDomain, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = $1 AND key = ANY($2::text[]) AND NOT is_deleted
		ORDER BY id`,
		environmentId, keys,
	)
}

func (r *FlagRepository) FindComparison(ctx context.Context, sourceEnvironmentId uint64, targetEnvironmentId uint64, differs bool, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags s
		WHERE environment_id = $1 AND NOT is_deleted AND archived_at IS NULL
			AND (NOT $3 OR NOT EXISTS (
				SELECT 1 FROM flags t
				WHERE t.environment_id = $2 AND t.key = s.key AND NOT t.is_deleted
					AND t.type = s.type AND t.name = s.name AND t.description IS NOT DISTINCT FROM s.description
					AND t.rules = s.rules AND (t.rollout - 'starts_at') IS NOT DISTINCT FROM (s.rollout - 'starts_at')
					AND t.starts_at = s.starts_at AND t.ends_at IS NOT DISTINCT FROM s.ends_at
					AND t.tags = s.tags AND t.temporary = s.temporary))
			AND id > $4
		ORDER BY id
		LIMIT $5`,
		sourceEnvironmentId, targetEnvironmentId, differs,
	)
}

func (r *FlagRepository) FindByAttribute(ctx context.Context, environmentIds []uint64, path string, segmentKeys []string, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = ANY($1::bigint[]) AND NOT is_deleted
			AND (attribute_paths ? $2 OR segment_keys ?| $3::text[])
			AND id > $4
		ORDER BY id
		LIMIT $5`,
		environmentIds, path, segmentKeys,
	)
}

func (r *FlagRepository) FindBySegment(ctx context.Context, environmentIds []uint64, key string, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = ANY($1::bigint[]) AND NOT is_deleted AND segment_keys ? $2
			AND id > $3
		ORDER BY id
		LIMIT $4`,
		environmentIds, key,
	)
}

func (r *FlagRepository) FindEnvironmentIdsBySegment(ctx context.Context, environmentIds []uint64, key string) ([]uint64, error) {
	return queryAll(ctx, r.pool, func(p FlagEnvironmentProjection) uint64 { return p.EnvironmentId }, `
		SELECT DISTINCT environment_id FROM flags
		WHERE environment_id = ANY($1::bigint[]) AND NOT is_deleted AND segment_keys ? $2
		ORDER BY environment_id`,
		environmentIds, key,
	)
}

func (r *FlagRepository) FindByIds(ctx context.Context, environmentId uint64, ids []uint64) ([]domain.Flag, error) {
	return queryAll(ctx, r.pool, toFlagDomain, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = $1 AND id = ANY($2::bigint[]) AND NOT is_deleted
		ORDER BY id`,
		environmentId, ids,
	)
}

func (r *FlagRepository) Update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	e := toFlagEntity(flag)
	return queryOne(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET name = $4, description = $5, rules = $6, rollout = $7, segment_keys = $8, attribute_paths = $9,
			starts_at = $10, ends_at = $11, updated_by = $12, version = version + 1
		WHERE id = $1 AND environment_id = $2 AND version = $3 AND archived_at IS NULL AND NOT is_deleted
		RETURNING `+flagColumns,
		e.Id, e.EnvironmentId, e.Version, e.Name, e.Description, e.Rules, e.Rollout, e.SegmentKeys, e.AttributePaths,
		e.StartsAt, e.EndsAt, e.UpdatedBy,
	)
}

func (r *FlagRepository) Patch(ctx context.Context, environmentId uint64, id uint64, patch domain.FlagPatch, updatedBy uint64) (domain.Flag, error) {
	return queryOne(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET enabled = COALESCE($3, enabled), tags = COALESCE($4::jsonb, tags),
			temporary = COALESCE($5, temporary), updated_by = $6
		WHERE id = $1 AND environment_id = $2 AND archived_at IS NULL AND NOT is_deleted
		RETURNING `+flagColumns,
		id, environmentId, patch.Enabled, patch.Tags, patch.Temporary, updatedBy,
	)
}

func (r *FlagRepository) Archive(ctx context.Context, environmentId uint64, ids []uint64, archivedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE flags SET archived_at = now(), updated_by = $3
		WHERE environment_id = $1 AND id = ANY($2::bigint[]) AND archived_at IS NULL AND NOT is_deleted`,
		environmentId, ids, archivedBy,
	)
}

func (r *FlagRepository) Unarchive(ctx context.Context, environmentId uint64, ids []uint64, unarchivedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE flags SET archived_at = NULL, updated_by = $3
		WHERE environment_id = $1 AND id = ANY($2::bigint[]) AND archived_at IS NOT NULL AND NOT is_deleted`,
		environmentId, ids, unarchivedBy,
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

package postgres

import (
	"context"
	"time"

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

type flagRows struct {
	ids, environmentIds, versions, createdBy                     []uint64
	keys, names, types, tags, rules, segmentKeys, attributePaths []string
	descriptions, rollouts                                       []*string
	enabled, temporary, isDeleted                                []bool
	startsAt, createdAt                                          []time.Time
	endsAt                                                       []*time.Time
	updatedBy                                                    []*uint64
}

func toFlagRows(flags []domain.Flag) (flagRows, error) {
	var rows flagRows
	for _, flag := range flags {
		e := toFlagEntity(flag)
		tags, err := jsonText(e.Tags)
		if err != nil {
			return flagRows{}, err
		}
		rules, err := jsonText(e.Rules)
		if err != nil {
			return flagRows{}, err
		}
		segmentKeys, err := jsonText(e.SegmentKeys)
		if err != nil {
			return flagRows{}, err
		}
		attributePaths, err := jsonText(e.AttributePaths)
		if err != nil {
			return flagRows{}, err
		}
		var rollout *string
		if e.Rollout != nil {
			text, err := jsonText(e.Rollout)
			if err != nil {
				return flagRows{}, err
			}
			rollout = &text
		}
		rows.ids, rows.environmentIds, rows.versions = append(rows.ids, e.Id), append(rows.environmentIds, e.EnvironmentId), append(rows.versions, e.Version)
		rows.keys, rows.names, rows.types = append(rows.keys, e.Key), append(rows.names, e.Name), append(rows.types, string(e.Type))
		rows.descriptions, rows.enabled, rows.tags = append(rows.descriptions, e.Description), append(rows.enabled, e.Enabled), append(rows.tags, tags)
		rows.temporary, rows.rules, rows.rollouts = append(rows.temporary, e.Temporary), append(rows.rules, rules), append(rows.rollouts, rollout)
		rows.segmentKeys, rows.attributePaths = append(rows.segmentKeys, segmentKeys), append(rows.attributePaths, attributePaths)
		rows.startsAt, rows.endsAt, rows.isDeleted = append(rows.startsAt, e.StartsAt), append(rows.endsAt, e.EndsAt), append(rows.isDeleted, e.IsDeleted)
		rows.createdBy, rows.createdAt, rows.updatedBy = append(rows.createdBy, e.CreatedBy), append(rows.createdAt, e.CreatedAt), append(rows.updatedBy, e.UpdatedBy)
	}
	return rows, nil
}

func (r *FlagRepository) Create(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	created, err := r.CreateMany(ctx, []domain.Flag{flag})
	if err != nil {
		return domain.Flag{}, err
	}
	return created[0], nil
}

func (r *FlagRepository) CreateMany(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error) {
	if len(flags) == 0 {
		return []domain.Flag{}, nil
	}
	rows, err := toFlagRows(flags)
	if err != nil {
		return nil, err
	}
	return queryAll(ctx, r.pool, toFlagDomain, `
		INSERT INTO flags (environment_id, key, name, description, type, enabled, tags, temporary, rules, rollout,
			segment_keys, attribute_paths, starts_at, ends_at, version, is_deleted, created_by, created_at)
		SELECT environment_id, key, name, description, type, enabled, tags::jsonb, temporary, rules::jsonb, rollout::jsonb,
			segment_keys::jsonb, attribute_paths::jsonb, starts_at, ends_at, version, is_deleted, created_by, created_at
		FROM unnest($1::bigint[], $2::text[], $3::text[], $4::text[], $5::text[], $6::boolean[], $7::text[],
			$8::boolean[], $9::text[], $10::text[], $11::text[], $12::text[], $13::timestamptz[], $14::timestamptz[],
			$15::bigint[], $16::boolean[], $17::bigint[], $18::timestamptz[])
			WITH ORDINALITY AS f (environment_id, key, name, description, type, enabled, tags, temporary, rules, rollout,
				segment_keys, attribute_paths, starts_at, ends_at, version, is_deleted, created_by, created_at, position)
		ORDER BY position
		RETURNING `+flagColumns,
		rows.environmentIds, rows.keys, rows.names, rows.descriptions, rows.types, rows.enabled, rows.tags, rows.temporary,
		rows.rules, rows.rollouts, rows.segmentKeys, rows.attributePaths, rows.startsAt, rows.endsAt, rows.versions,
		rows.isDeleted, rows.createdBy, rows.createdAt,
	)
}

func (r *FlagRepository) FindByEnvironment(ctx context.Context, environmentId uint64, filter domain.FlagFilter, page domain.PageRequest) (domain.Page[domain.FlagSummary], error) {
	tags := filter.Tags
	if tags == nil {
		tags = []string{}
	}
	return queryPage(ctx, r.pool, toFlagSummaryDomain, func(p FlagSummaryProjection) uint64 { return p.Id }, page, `
		SELECT id, environment_id, key, name, description, type, enabled, tags, temporary, rollout, starts_at, ends_at,
			archived_at
		FROM flags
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

func (r *FlagRepository) FindComparison(ctx context.Context, sourceEnvironmentId uint64, targetEnvironmentId uint64, differs bool, now time.Time, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	return queryPage(ctx, r.pool, toFlagDomain, func(e FlagEntity) uint64 { return e.Id }, page, `
		SELECT `+flagColumns+` FROM flags s
		WHERE environment_id = $1 AND NOT is_deleted AND archived_at IS NULL
			AND (NOT $3 OR NOT EXISTS (
				SELECT 1 FROM flags t
				WHERE t.environment_id = $2 AND t.key = s.key AND NOT t.is_deleted
					AND t.type = s.type AND t.name = s.name AND t.description IS NOT DISTINCT FROM s.description
					AND t.rules = s.rules AND (t.rollout - 'starts_at') IS NOT DISTINCT FROM (s.rollout - 'starts_at')
					AND (t.starts_at = s.starts_at OR (t.starts_at <= $4 AND s.starts_at <= $4))
					AND t.ends_at IS NOT DISTINCT FROM s.ends_at
					AND t.tags = s.tags AND t.temporary = s.temporary))
			AND id > $5
		ORDER BY id
		LIMIT $6`,
		sourceEnvironmentId, targetEnvironmentId, differs, now,
	)
}

func (r *FlagRepository) FindByAttribute(ctx context.Context, environmentIds []uint64, path string, segmentKeys []string, page domain.PageRequest) (domain.Page[domain.FlagRef], error) {
	return queryPage(ctx, r.pool, toFlagRefDomain, func(p FlagRefProjection) uint64 { return p.Id }, page, `
		SELECT f.id, f.key, f.name, f.environment_id, e.key AS environment_key
		FROM flags f
		JOIN environments e ON e.id = f.environment_id
		WHERE f.environment_id = ANY($1::bigint[]) AND NOT f.is_deleted
			AND (f.attribute_paths ? $2 OR f.segment_keys ?| $3::text[])
			AND f.id > $4
		ORDER BY f.id
		LIMIT $5`,
		environmentIds, path, segmentKeys,
	)
}

func (r *FlagRepository) FindBySegment(ctx context.Context, environmentIds []uint64, key string, page domain.PageRequest) (domain.Page[domain.FlagRef], error) {
	return queryPage(ctx, r.pool, toFlagRefDomain, func(p FlagRefProjection) uint64 { return p.Id }, page, `
		SELECT f.id, f.key, f.name, f.environment_id, e.key AS environment_key
		FROM flags f
		JOIN environments e ON e.id = f.environment_id
		WHERE f.environment_id = ANY($1::bigint[]) AND NOT f.is_deleted AND f.segment_keys ? $2
			AND f.id > $3
		ORDER BY f.id
		LIMIT $4`,
		environmentIds, key,
	)
}

func (r *FlagRepository) FindEnvironmentIdsBySegment(ctx context.Context, environmentIds []uint64, key string) ([]uint64, error) {
	return queryAll(ctx, r.pool, func(p IdProjection) uint64 { return p.Id }, `
		SELECT DISTINCT environment_id AS id FROM flags
		WHERE environment_id = ANY($1::bigint[]) AND NOT is_deleted AND segment_keys ? $2
		ORDER BY id`,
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

func (r *FlagRepository) FindActiveByEnvironment(ctx context.Context, environmentId uint64) ([]domain.Flag, error) {
	return queryAll(ctx, r.pool, toFlagDomain, `
		SELECT `+flagColumns+` FROM flags
		WHERE environment_id = $1 AND NOT is_deleted AND archived_at IS NULL
		ORDER BY id`,
		environmentId,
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

func (r *FlagRepository) UpdatePromoted(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error) {
	if len(flags) == 0 {
		return []domain.Flag{}, nil
	}
	rows, err := toFlagRows(flags)
	if err != nil {
		return nil, err
	}
	return queryAll(ctx, r.pool, toFlagDomain, `
		UPDATE flags SET name = new_name, description = new_description, rules = new_rules::jsonb,
			rollout = new_rollout::jsonb, segment_keys = new_segment_keys::jsonb,
			attribute_paths = new_attribute_paths::jsonb, starts_at = new_starts_at, ends_at = new_ends_at,
			tags = new_tags::jsonb, temporary = new_temporary, updated_by = new_updated_by, version = version + 1
		FROM unnest($1::bigint[], $2::bigint[], $3::bigint[], $4::text[], $5::text[], $6::text[], $7::text[],
			$8::text[], $9::text[], $10::timestamptz[], $11::timestamptz[], $12::text[], $13::boolean[], $14::bigint[])
			AS promoted (flag_id, flag_environment_id, read_version, new_name, new_description, new_rules, new_rollout,
				new_segment_keys, new_attribute_paths, new_starts_at, new_ends_at, new_tags, new_temporary, new_updated_by)
		WHERE id = flag_id AND environment_id = flag_environment_id AND version = read_version AND archived_at IS NULL
			AND NOT is_deleted
		RETURNING `+flagColumns,
		rows.ids, rows.environmentIds, rows.versions, rows.names, rows.descriptions, rows.rules, rows.rollouts,
		rows.segmentKeys, rows.attributePaths, rows.startsAt, rows.endsAt, rows.tags, rows.temporary, rows.updatedBy,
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

func (r *FlagRepository) Archive(ctx context.Context, environmentId uint64, ids []uint64, archivedBy uint64) ([]domain.Flag, error) {
	return queryAll(ctx, r.pool, toFlagDomain, `
		WITH archived AS (
			UPDATE flags SET archived_at = now(), updated_by = $3
			WHERE environment_id = $1 AND id = ANY($2::bigint[]) AND archived_at IS NULL AND NOT is_deleted
			RETURNING `+flagColumns+`
		)
		SELECT `+flagColumns+` FROM archived
		ORDER BY id`,
		environmentId, ids, archivedBy,
	)
}

func (r *FlagRepository) Unarchive(ctx context.Context, environmentId uint64, ids []uint64, unarchivedBy uint64) ([]domain.Flag, error) {
	return queryAll(ctx, r.pool, toFlagDomain, `
		WITH unarchived AS (
			UPDATE flags SET archived_at = NULL, updated_by = $3
			WHERE environment_id = $1 AND id = ANY($2::bigint[]) AND archived_at IS NOT NULL AND NOT is_deleted
			RETURNING `+flagColumns+`
		)
		SELECT `+flagColumns+` FROM unarchived
		ORDER BY id`,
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

func (r *FlagRepository) DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error {
	return exec(ctx, r.pool, `
		UPDATE flags SET is_deleted = TRUE, updated_by = $2
		WHERE environment_id IN (SELECT id FROM environments WHERE project_id = ANY($1::bigint[]) AND NOT is_deleted) AND NOT is_deleted`,
		projectIds, deletedBy,
	)
}

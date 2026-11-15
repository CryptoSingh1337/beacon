package postgres

import (
	"context"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const flagVersionColumns = `id, flag_id, version, snapshot, created_by, created_at`

type FlagVersionRepository struct {
	pool *pgxpool.Pool
}

func NewFlagVersionRepository(pool *pgxpool.Pool) *FlagVersionRepository {
	return &FlagVersionRepository{pool: pool}
}

func (r *FlagVersionRepository) Create(ctx context.Context, versions []domain.FlagVersion) error {
	if len(versions) == 0 {
		return nil
	}
	var flagIds, numbers, createdBy []uint64
	var snapshots []string
	var createdAt []time.Time
	for _, version := range versions {
		e := toFlagVersionEntity(version)
		snapshot, err := jsonText(e.Snapshot)
		if err != nil {
			return err
		}
		flagIds, numbers, snapshots = append(flagIds, e.FlagId), append(numbers, e.Version), append(snapshots, snapshot)
		createdBy, createdAt = append(createdBy, e.CreatedBy), append(createdAt, e.CreatedAt)
	}
	return exec(ctx, r.pool, `
		INSERT INTO flag_versions (flag_id, version, snapshot, created_by, created_at)
		SELECT flag_id, version, snapshot::jsonb, created_by, created_at
		FROM unnest($1::bigint[], $2::bigint[], $3::text[], $4::bigint[], $5::timestamptz[])
			AS v (flag_id, version, snapshot, created_by, created_at)`,
		flagIds, numbers, snapshots, createdBy, createdAt,
	)
}

func (r *FlagVersionRepository) FindByFlag(ctx context.Context, flagId uint64, page domain.PageRequest) (domain.Page[domain.FlagVersionWithAuthor], error) {
	if page.Cursor == 0 {
		page.Cursor = math.MaxInt64
	}
	return queryPage(ctx, r.pool, toFlagVersionWithAuthorDomain, func(p FlagVersionWithAuthorProjection) uint64 { return p.Version }, page, `
		SELECT v.version, v.snapshot, u.name AS created_by, v.created_at
		FROM flag_versions v
		JOIN users u ON u.id = v.created_by
		WHERE v.flag_id = $1 AND v.version < $2::bigint
		ORDER BY v.version DESC
		LIMIT $3`,
		flagId,
	)
}

func (r *FlagVersionRepository) FindByVersion(ctx context.Context, flagId uint64, version uint64) (domain.FlagVersion, error) {
	return queryOne(ctx, r.pool, toFlagVersionDomain, `
		SELECT `+flagVersionColumns+` FROM flag_versions
		WHERE flag_id = $1 AND version = $2`,
		flagId, version,
	)
}

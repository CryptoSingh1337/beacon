package postgres

import (
	"context"
	"math"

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

func (r *FlagVersionRepository) Create(ctx context.Context, version domain.FlagVersion) error {
	e := toFlagVersionEntity(version)
	return exec(ctx, r.pool, `
		INSERT INTO flag_versions (flag_id, version, snapshot, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		e.FlagId, e.Version, e.Snapshot, e.CreatedBy, e.CreatedAt,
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

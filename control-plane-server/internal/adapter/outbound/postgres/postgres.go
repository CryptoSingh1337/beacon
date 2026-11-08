package postgres

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	uniqueViolation          = "23505"
	characterNotInRepertoire = "22021"
	untranslatableCharacter  = "22P05"
)

var errUnstorableText = fmt.Errorf("%w: text can't contain NUL characters or invalid UTF-8", domain.ErrInvalidInput)

var uniqueErrors = map[string]error{
	"users_email_key":                                    domain.ErrEmailTaken,
	"user_identities_provider_subject_key":               domain.ErrIdentityLinked,
	"environments_project_id_key_key":                    domain.ErrEnvironmentKeyTaken,
	"flags_environment_id_key_key":                       domain.ErrFlagKeyTaken,
	"invitations_project_id_email_key":                   domain.ErrInvitationPending,
	"project_members_project_id_user_id_key":             domain.ErrAlreadyMember,
	"roles_project_id_name_key":                          domain.ErrRoleNameTaken,
	"policies_project_id_name_key":                       domain.ErrPolicyNameTaken,
	"organization_members_organization_id_user_id_key":   domain.ErrAlreadyOrganizationMember,
	"organization_invitations_organization_id_email_key": domain.ErrInvitationPending,
	"context_attributes_project_id_path_key":             domain.ErrAttributePathTaken,
	"rollout_strategies_project_id_name_key":             domain.ErrRolloutStrategyNameTaken,
	"segments_project_id_key_key":                        domain.ErrSegmentKeyTaken,
}

type txKey struct{}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PoolConfig struct {
	Url               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

func NewPool(ctx context.Context, cfg PoolConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.Url)
	if err != nil {
		return nil, err
	}
	poolCfg.MaxConns = cmp.Or(cfg.MaxConns, poolCfg.MaxConns)
	poolCfg.MinConns = cmp.Or(cfg.MinConns, poolCfg.MinConns)
	poolCfg.MaxConnLifetime = cmp.Or(cfg.MaxConnLifetime, poolCfg.MaxConnLifetime)
	poolCfg.MaxConnIdleTime = cmp.Or(cfg.MaxConnIdleTime, poolCfg.MaxConnIdleTime)
	poolCfg.HealthCheckPeriod = cmp.Or(cfg.HealthCheckPeriod, poolCfg.HealthCheckPeriod)
	poolCfg.ConnConfig.Tracer = queryTracer{}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

type Transactor struct {
	pool *pgxpool.Pool
}

func NewTransactor(pool *pgxpool.Pool) *Transactor {
	return &Transactor{pool: pool}
}

func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func conn(ctx context.Context, pool *pgxpool.Pool) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

func queryOne[E, D any](ctx context.Context, pool *pgxpool.Pool, toDomain func(E) D, sql string, args ...any) (D, error) {
	rows, _ := conn(ctx, pool).Query(ctx, sql, args...)
	entity, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[E])
	if err != nil {
		var zero D
		return zero, translate(err)
	}
	return toDomain(entity), nil
}

func queryAll[E, D any](ctx context.Context, pool *pgxpool.Pool, toDomain func(E) D, sql string, args ...any) ([]D, error) {
	rows, _ := conn(ctx, pool).Query(ctx, sql, args...)
	result, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (D, error) {
		entity, err := pgx.RowToStructByName[E](row)
		return toDomain(entity), err
	})
	return result, translate(err)
}

func queryPage[E, D any](ctx context.Context, pool *pgxpool.Pool, toDomain func(E) D, cursorOf func(E) uint64, page domain.PageRequest, sql string, args ...any) (domain.Page[D], error) {
	rows, _ := conn(ctx, pool).Query(ctx, sql, append(args, page.Cursor, page.Limit+1)...)
	entities, err := pgx.CollectRows(rows, pgx.RowToStructByName[E])
	if err != nil {
		return domain.Page[D]{}, translate(err)
	}
	var result domain.Page[D]
	if len(entities) > page.Limit {
		entities = entities[:page.Limit]
		cursor := cursorOf(entities[page.Limit-1])
		result.NextCursor = &cursor
	}
	result.Items = make([]D, 0, len(entities))
	for _, entity := range entities {
		result.Items = append(result.Items, toDomain(entity))
	}
	return result, nil
}

func exec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) error {
	_, err := conn(ctx, pool).Exec(ctx, sql, args...)
	return translate(err)
}

func translate(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && uniqueErrors[pgErr.ConstraintName] != nil:
		return uniqueErrors[pgErr.ConstraintName]
	case errors.As(err, &pgErr) && (pgErr.Code == characterNotInRepertoire || pgErr.Code == untranslatableCharacter):
		return errUnstorableText
	}
	return err
}

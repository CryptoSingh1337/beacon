package postgres

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
	deadlockDetected         = "40P01"
	lockNotAvailable         = "55P03"
	queryCanceled            = "57014"
	idleInTransactionTimeout = "25P03"
	transactionTimeout       = "25P04"
)

var errUnstorableText = fmt.Errorf("%w: text can't contain NUL characters or invalid UTF-8", domain.ErrInvalidInput)

var errNoTransaction = errors.New("a lock needs an open transaction")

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
	Url                             string
	MaxConns                        int32
	MinConns                        int32
	MaxConnLifetime                 time.Duration
	MaxConnIdleTime                 time.Duration
	HealthCheckPeriod               time.Duration
	LockTimeout                     time.Duration
	StatementTimeout                time.Duration
	IdleInTransactionSessionTimeout time.Duration
	TransactionTimeout              time.Duration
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
	timeouts := map[string]time.Duration{
		"lock_timeout":                        cfg.LockTimeout,
		"statement_timeout":                   cfg.StatementTimeout,
		"idle_in_transaction_session_timeout": cfg.IdleInTransactionSessionTimeout,
		"transaction_timeout":                 cfg.TransactionTimeout,
	}
	for name, timeout := range timeouts {
		if timeout > 0 {
			poolCfg.ConnConfig.RuntimeParams[name] = strconv.FormatInt(timeout.Milliseconds(), 10)
		}
	}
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

func (t *Transactor) WithinOrganizationTx(ctx context.Context, organizationId uint64, fn func(ctx context.Context) error) error {
	return t.WithinTx(ctx, func(ctx context.Context) error {
		if err := t.LockOrganization(ctx, organizationId); err != nil {
			return err
		}
		return fn(ctx)
	})
}

func (t *Transactor) WithinProjectTx(ctx context.Context, projectId uint64, fn func(ctx context.Context) error) error {
	return t.WithinTx(ctx, func(ctx context.Context) error {
		if err := t.LockProject(ctx, projectId); err != nil {
			return err
		}
		return fn(ctx)
	})
}

func (t *Transactor) LockUser(ctx context.Context, userId uint64) error {
	return t.lock(ctx, `SELECT id FROM users WHERE id = $1 AND NOT is_deleted FOR NO KEY UPDATE`, userId)
}

func (t *Transactor) LockOrganization(ctx context.Context, organizationId uint64) error {
	return t.lock(ctx, `SELECT id FROM organizations WHERE id = $1 AND NOT is_deleted FOR NO KEY UPDATE`, organizationId)
}

func (t *Transactor) LockProject(ctx context.Context, projectId uint64) error {
	return t.lock(ctx, `SELECT id FROM projects WHERE id = $1 AND NOT is_deleted FOR NO KEY UPDATE`, projectId)
}

func (t *Transactor) LockOrganizationProjects(ctx context.Context, organizationId uint64) ([]uint64, error) {
	return t.lockRows(ctx, `SELECT id FROM projects WHERE organization_id = $1 AND NOT is_deleted ORDER BY id FOR NO KEY UPDATE`, organizationId)
}

func (t *Transactor) lock(ctx context.Context, sql string, id uint64) error {
	ids, err := t.lockRows(ctx, sql, id)
	if err == nil && len(ids) == 0 {
		return domain.ErrNotFound
	}
	return err
}

func (t *Transactor) lockRows(ctx context.Context, sql string, id uint64) ([]uint64, error) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	if !ok {
		return nil, errNoTransaction
	}
	rows, _ := tx.Query(ctx, sql, id)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uint64])
	return ids, translate(err)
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

func jsonText(value any) (string, error) {
	text, err := json.Marshal(value)
	return string(text), err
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
	case errors.As(err, &pgErr) && (pgErr.Code == deadlockDetected || pgErr.Code == lockNotAvailable):
		return domain.ErrConcurrentChange
	case errors.As(err, &pgErr) && (pgErr.Code == queryCanceled || pgErr.Code == idleInTransactionTimeout || pgErr.Code == transactionTimeout):
		return domain.ErrDatabaseBusy
	}
	return err
}

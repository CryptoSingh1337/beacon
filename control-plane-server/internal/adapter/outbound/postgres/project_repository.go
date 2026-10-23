package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const projectColumns = `id, key, name, description, is_deleted, created_by, updated_by, created_at, updated_at`

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (r *ProjectRepository) Create(ctx context.Context, project domain.Project) (domain.Project, error) {
	e := toProjectEntity(project)
	return queryOne(ctx, r.pool, toProjectDomain, `
		INSERT INTO projects (key, name, description, is_deleted, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+projectColumns,
		e.Key, e.Name, e.Description, e.IsDeleted, e.CreatedBy, e.CreatedAt, e.UpdatedAt,
	)
}

func (r *ProjectRepository) FindById(ctx context.Context, id uint64) (domain.Project, error) {
	return queryOne(ctx, r.pool, toProjectDomain, `SELECT `+projectColumns+` FROM projects WHERE id = $1 AND NOT is_deleted`, id)
}

func (r *ProjectRepository) FindByKey(ctx context.Context, key string) (domain.Project, error) {
	return queryOne(ctx, r.pool, toProjectDomain, `SELECT `+projectColumns+` FROM projects WHERE key = $1 AND NOT is_deleted`, key)
}

func (r *ProjectRepository) FindByMember(ctx context.Context, userId uint64) ([]domain.Project, error) {
	return queryAll(ctx, r.pool, toProjectDomain, `
		SELECT `+projectColumns+` FROM projects
		WHERE NOT is_deleted AND id IN (
			SELECT subject_id FROM user_subject_roles
			WHERE user_id = $1 AND subject_type = $2 AND NOT is_deleted
		)
		ORDER BY id`,
		userId, domain.PROJECT,
	)
}

func (r *ProjectRepository) Update(ctx context.Context, project domain.Project) (domain.Project, error) {
	e := toProjectEntity(project)
	return queryOne(ctx, r.pool, toProjectDomain, `
		UPDATE projects SET name = $2, description = $3, updated_by = $4
		WHERE id = $1 AND NOT is_deleted
		RETURNING `+projectColumns,
		e.Id, e.Name, e.Description, e.UpdatedBy,
	)
}

func (r *ProjectRepository) Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Project, error) {
	return queryOne(ctx, r.pool, toProjectDomain, `
		UPDATE projects SET is_deleted = TRUE, updated_by = $2
		WHERE id = $1 AND NOT is_deleted
		RETURNING `+projectColumns,
		id, deletedBy,
	)
}

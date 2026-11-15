package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestProjectRepository_DeleteManyProjects(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user := createUser(t, pool, "alice@example.com")
	at := time.Now().UTC().Truncate(time.Microsecond)
	var all []domain.Project
	for _, name := range []string{"checkout", "search", "kept"} {
		project := newProject(t, pool, user.Id, name)
		environment := newEnvironment(t, pool, user.Id, project.Id, "production")
		if _, err := NewFlagRepository(pool).Create(ctx, domain.Flag{EnvironmentId: environment.Id, Key: "dark", Name: "Dark", Type: domain.BOOLEAN, Rules: []domain.FlagRule{}, StartsAt: at, Version: 1, CreatedBy: user.Id, CreatedAt: at}); err != nil {
			t.Fatalf("Create flag in %s: %v", name, err)
		}
		if _, err := NewSegmentRepository(pool).Create(ctx, domain.Segment{ProjectId: project.Id, Key: "staff", Name: "Staff", Expression: "Rider.staff == true", Version: 1, CreatedBy: user.Id, CreatedAt: at}); err != nil {
			t.Fatalf("Create segment in %s: %v", name, err)
		}
		if _, err := NewContextAttributeRepository(pool).Create(ctx, domain.ContextAttribute{ProjectId: project.Id, Path: "Rider.id", Type: domain.AttributeString, Version: 1, CreatedBy: user.Id, CreatedAt: at}); err != nil {
			t.Fatalf("Create attribute in %s: %v", name, err)
		}
		all = append(all, project)
	}
	ids := []uint64{all[0].Id, all[1].Id}

	deleted, err := NewProjectRepository(pool).Delete(ctx, ids, user.Id)
	if err != nil || len(deleted) != 2 || !deleted[0].IsDeleted || *deleted[1].UpdatedBy != user.Id {
		t.Fatalf("Delete = %+v, %v, want both projects deleted by alice", deleted, err)
	}
	if err := NewFlagRepository(pool).DeleteByProjects(ctx, ids, user.Id); err != nil {
		t.Fatalf("flags DeleteByProjects: %v", err)
	}
	if err := NewSegmentRepository(pool).DeleteByProjects(ctx, ids, user.Id); err != nil {
		t.Fatalf("segments DeleteByProjects: %v", err)
	}
	if err := NewContextAttributeRepository(pool).DeleteByProjects(ctx, ids, user.Id); err != nil {
		t.Fatalf("attributes DeleteByProjects: %v", err)
	}
	if err := NewEnvironmentRepository(pool).DeleteByProjects(ctx, ids, user.Id); err != nil {
		t.Fatalf("environments DeleteByProjects: %v", err)
	}

	live := map[string]string{
		"projects":     `SELECT count(*) FROM projects WHERE id = $1 AND NOT is_deleted`,
		"environments": `SELECT count(*) FROM environments WHERE project_id = $1 AND NOT is_deleted`,
		"flags":        `SELECT count(*) FROM flags f JOIN environments e ON e.id = f.environment_id WHERE e.project_id = $1 AND NOT f.is_deleted`,
		"segments":     `SELECT count(*) FROM segments WHERE project_id = $1 AND NOT is_deleted`,
		"attributes":   `SELECT count(*) FROM context_attributes WHERE project_id = $1 AND NOT is_deleted`,
	}
	for i, project := range all {
		want := 0
		if i == 2 {
			want = 1
		}
		for table, sql := range live {
			var count int
			if err := pool.QueryRow(ctx, sql, project.Id).Scan(&count); err != nil || count != want {
				t.Fatalf("live %s of %s = %d, %v, want %d", table, project.Name, count, err, want)
			}
		}
	}
	if again, err := NewProjectRepository(pool).Delete(ctx, ids, user.Id); err != nil || len(again) != 0 {
		t.Fatalf("second Delete = %+v, %v, want nothing deleted", again, err)
	}
}

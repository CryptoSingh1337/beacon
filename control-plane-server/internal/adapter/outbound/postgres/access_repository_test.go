package postgres

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func newProject(t *testing.T, pool *pgxpool.Pool, userId uint64, name string) domain.Project {
	t.Helper()
	project, err := NewProjectRepository(pool).Create(context.Background(), domain.Project{Key: name, Name: name, CreatedBy: userId, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}
	return project
}

func newEnvironment(t *testing.T, pool *pgxpool.Pool, userId uint64, projectId uint64, key string) domain.Environment {
	t.Helper()
	environment, err := NewEnvironmentRepository(pool).Create(context.Background(), domain.Environment{
		ProjectId: projectId,
		Key:       key,
		Name:      key,
		CreatedBy: userId,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Create environment: %v", err)
	}
	return environment
}

func assignRole(t *testing.T, pool *pgxpool.Pool, userId uint64, roleName string, subjectType domain.SubjectType, subjectId uint64) {
	t.Helper()
	ctx := context.Background()
	role, err := NewRoleRepository(pool).FindByName(ctx, roleName)
	if err != nil {
		t.Fatalf("FindByName %s: %v", roleName, err)
	}
	_, err = NewAccessRepository(pool).AssignRole(ctx, domain.UserSubjectRole{
		UserId:      userId,
		RoleId:      role.Id,
		SubjectId:   subjectId,
		SubjectType: subjectType,
		CreatedBy:   userId,
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("AssignRole: %v", err)
	}
}

func addOverride(t *testing.T, pool *pgxpool.Pool, userId uint64, permission string, effect domain.Effect, subjectType domain.SubjectType, subjectId uint64) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO user_permission_overrides (user_id, permission_id, effect, subject_type, subject_id, created_by)
		SELECT $1, id, $3, $4, $5, $1 FROM permissions WHERE name = $2`,
		userId, permission, effect, subjectType, subjectId,
	)
	if err != nil {
		t.Fatalf("adding override: %v", err)
	}
}

func roleGrants(subjectType domain.SubjectType, role string, permissions ...string) []domain.Grant {
	grants := make([]domain.Grant, 0, len(permissions))
	for _, permission := range permissions {
		grants = append(grants, domain.Grant{SubjectType: subjectType, Role: role, Permission: permission, Effect: domain.ALLOW})
	}
	return grants
}

func sameGrants(got []domain.Grant, want []domain.Grant) bool {
	compare := func(a, b domain.Grant) int {
		return cmp.Or(cmp.Compare(a.SubjectType, b.SubjectType), cmp.Compare(a.Permission, b.Permission), cmp.Compare(a.Effect, b.Effect))
	}
	got, want = slices.Clone(got), slices.Clone(want)
	slices.SortFunc(got, compare)
	slices.SortFunc(want, compare)
	return slices.Equal(got, want)
}

func TestRoleRepository_Seeds(t *testing.T) {
	roles := NewRoleRepository(newTestPool(t))
	for _, name := range []string{domain.OwnerRole, domain.EditorRole, domain.ViewerRole} {
		if _, err := roles.FindByName(context.Background(), name); err != nil {
			t.Fatalf("FindByName %s: %v", name, err)
		}
	}
	if _, err := roles.FindByName(context.Background(), "ADMIN"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByName ADMIN err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	checkout := newProject(t, pool, user.Id, "Checkout")
	production := newEnvironment(t, pool, user.Id, checkout.Id, "production")
	search := newProject(t, pool, user.Id, "Search")
	elsewhere := newEnvironment(t, pool, user.Id, search.Id, "production")

	assignRole(t, pool, user.Id, domain.ViewerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, user.Id, domain.OwnerRole, domain.ENVIRONMENT, production.Id)
	assignRole(t, pool, user.Id, domain.OwnerRole, domain.ENVIRONMENT, elsewhere.Id)
	addOverride(t, pool, user.Id, domain.EnvironmentDelete, domain.DENY, domain.ENVIRONMENT, production.Id)

	access := NewAccessRepository(pool)
	owner := []string{domain.ProjectRead, domain.ProjectUpdate, domain.ProjectDelete, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.EnvironmentDelete, domain.MemberInvite}
	projectOnly := roleGrants(domain.PROJECT, domain.ViewerRole, domain.ProjectRead)
	withEnvironment := slices.Concat(roleGrants(domain.ENVIRONMENT, domain.OwnerRole, owner...), projectOnly, []domain.Grant{
		{SubjectType: domain.ENVIRONMENT, Permission: domain.EnvironmentDelete, Effect: domain.DENY, Override: true},
	})

	tests := []struct {
		name          string
		projectId     uint64
		environmentId uint64
		want          []domain.Grant
	}{
		{"project", checkout.Id, 0, projectOnly},
		{"environment", checkout.Id, production.Id, withEnvironment},
		{"environment of another project", checkout.Id, elsewhere.Id, projectOnly},
		{"project without a role", search.Id, 0, []domain.Grant{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := access.FindGrants(ctx, user.Id, tt.projectId, tt.environmentId)
			if err != nil {
				t.Fatalf("FindGrants: %v", err)
			}
			if !sameGrants(got, tt.want) {
				t.Fatalf("FindGrants = %+v, want %+v", got, tt.want)
			}
		})
	}

	if err := access.DeleteEnvironmentAccess(ctx, production.Id, user.Id); err != nil {
		t.Fatalf("DeleteEnvironmentAccess: %v", err)
	}
	if got, _ := access.FindGrants(ctx, user.Id, checkout.Id, production.Id); !sameGrants(got, projectOnly) {
		t.Fatalf("after DeleteEnvironmentAccess FindGrants = %+v, want %+v", got, projectOnly)
	}

	assignRole(t, pool, user.Id, domain.EditorRole, domain.ENVIRONMENT, production.Id)
	if err := access.DeleteProjectAccess(ctx, checkout.Id, user.Id); err != nil {
		t.Fatalf("DeleteProjectAccess: %v", err)
	}
	if got, _ := access.FindGrants(ctx, user.Id, checkout.Id, production.Id); len(got) != 0 {
		t.Fatalf("after DeleteProjectAccess FindGrants = %+v, want none", got)
	}
	if got, _ := access.FindGrants(ctx, user.Id, search.Id, elsewhere.Id); !sameGrants(got, roleGrants(domain.ENVIRONMENT, domain.OwnerRole, owner...)) {
		t.Fatalf("other project FindGrants = %+v, want its environment role untouched", got)
	}
}

func TestAccessRepository_FindProjectGrants(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	users := NewUserRepository(pool)
	alice, err := users.Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create alice: %v", err)
	}
	bob, err := users.Create(ctx, newUser("bob@example.com"))
	if err != nil {
		t.Fatalf("Create bob: %v", err)
	}
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	search := newProject(t, pool, alice.Id, "Search")
	archived := newProject(t, pool, alice.Id, "Archived")
	billing := newProject(t, pool, bob.Id, "Billing")

	assignRole(t, pool, alice.Id, domain.ViewerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.ENVIRONMENT, production.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.PROJECT, search.Id)
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, archived.Id)
	assignRole(t, pool, bob.Id, domain.OwnerRole, domain.PROJECT, billing.Id)
	addOverride(t, pool, alice.Id, domain.MemberInvite, domain.ALLOW, domain.PROJECT, checkout.Id)
	addOverride(t, pool, alice.Id, domain.EnvironmentDelete, domain.DENY, domain.ENVIRONMENT, production.Id)
	if _, err := NewProjectRepository(pool).Delete(ctx, archived.Id, alice.Id); err != nil {
		t.Fatalf("Delete archived: %v", err)
	}

	got, err := NewAccessRepository(pool).FindProjectGrants(ctx, alice.Id)
	if err != nil {
		t.Fatalf("FindProjectGrants: %v", err)
	}
	want := map[uint64][]domain.Grant{
		checkout.Id: slices.Concat(roleGrants(domain.PROJECT, domain.ViewerRole, domain.ProjectRead), []domain.Grant{
			{SubjectType: domain.PROJECT, Permission: domain.MemberInvite, Effect: domain.ALLOW, Override: true},
		}),
		search.Id: roleGrants(domain.PROJECT, domain.EditorRole, domain.ProjectRead, domain.EnvironmentCreate, domain.EnvironmentUpdate),
	}
	if len(got) != len(want) {
		t.Fatalf("FindProjectGrants = %+v, want grants for projects %d and %d only", got, checkout.Id, search.Id)
	}
	for projectId, grants := range want {
		if !sameGrants(got[projectId], grants) {
			t.Fatalf("project %d grants = %+v, want %+v", projectId, got[projectId], grants)
		}
	}
}

func TestAccessRepository_FindRole(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	assignRole(t, pool, user.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	access := NewAccessRepository(pool)

	role, err := access.FindRole(ctx, user.Id, domain.PROJECT, checkout.Id)
	if err != nil || role.UserId != user.Id || role.SubjectId != checkout.Id || role.SubjectType != domain.PROJECT {
		t.Fatalf("FindRole = %+v, %v, want the role on project %d", role, err, checkout.Id)
	}
	if _, err := access.FindRole(ctx, user.Id, domain.PROJECT, search.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindRole on another project err = %v, want %v", err, domain.ErrNotFound)
	}

	duplicate := domain.UserSubjectRole{UserId: user.Id, RoleId: role.RoleId, SubjectId: checkout.Id, SubjectType: domain.PROJECT, CreatedBy: user.Id, CreatedAt: time.Now().UTC()}
	if _, err := access.AssignRole(ctx, duplicate); !errors.Is(err, domain.ErrAlreadyMember) {
		t.Fatalf("duplicate AssignRole err = %v, want %v", err, domain.ErrAlreadyMember)
	}

	if err := access.DeleteProjectAccess(ctx, checkout.Id, user.Id); err != nil {
		t.Fatalf("DeleteProjectAccess: %v", err)
	}
	if _, err := access.FindRole(ctx, user.Id, domain.PROJECT, checkout.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindRole after DeleteProjectAccess err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository_RoleWithoutPermissions(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	if _, err := pool.Exec(ctx, `INSERT INTO roles (name, description) VALUES ('EMPTY', 'No permissions')`); err != nil {
		t.Fatalf("adding role: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM user_subject_roles WHERE role_id IN (SELECT id FROM roles WHERE name = 'EMPTY')`)
		_, _ = pool.Exec(ctx, `DELETE FROM roles WHERE name = 'EMPTY'`)
	})
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	project := newProject(t, pool, user.Id, "Checkout")
	assignRole(t, pool, user.Id, "EMPTY", domain.PROJECT, project.Id)

	got, err := NewAccessRepository(pool).FindGrants(ctx, user.Id, project.Id, 0)
	want := []domain.Grant{{SubjectType: domain.PROJECT, Role: "EMPTY", Effect: domain.ALLOW}}
	if err != nil || !sameGrants(got, want) {
		t.Fatalf("FindGrants = %+v, %v, want %+v", got, err, want)
	}
}

func TestProjectRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	projects := NewProjectRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	newProject(t, pool, user.Id, "Search")
	assignRole(t, pool, user.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)

	members, err := projects.FindByMember(ctx, user.Id)
	if err != nil || len(members) != 1 || members[0].Id != checkout.Id {
		t.Fatalf("FindByMember = %+v, %v, want only project %d", members, err, checkout.Id)
	}
	if none, err := projects.FindByMember(ctx, 999); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("FindByMember without roles = %#v, %v, want an empty slice", none, err)
	}
	if found, err := projects.FindByKey(ctx, "Checkout"); err != nil || found.Id != checkout.Id || found.Key != "Checkout" {
		t.Fatalf("FindByKey = %+v, %v, want project %d", found, err, checkout.Id)
	}
	if _, err := projects.FindByKey(ctx, "checkout"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByKey in another case err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := projects.Create(ctx, domain.Project{Key: "Checkout", Name: "Copy", CreatedBy: user.Id, CreatedAt: time.Now().UTC()}); err == nil {
		t.Fatalf("Create with a taken key succeeded, want an error")
	}

	checkout.Name, checkout.Description, checkout.UpdatedBy = "Billing", new("Invoices"), &user.Id
	updated, err := projects.Update(ctx, checkout)
	if err != nil || updated.Name != "Billing" || *updated.Description != "Invoices" || *updated.UpdatedBy != user.Id || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new name and description with updated_at set", updated, err)
	}

	if _, err := projects.Delete(ctx, checkout.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := projects.FindById(ctx, checkout.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := projects.FindByKey(ctx, checkout.Key); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByKey after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := projects.Update(ctx, checkout); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := projects.Delete(ctx, checkout.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if members, _ := projects.FindByMember(ctx, user.Id); len(members) != 0 {
		t.Fatalf("FindByMember after Delete = %+v, want none", members)
	}
}

func TestEnvironmentRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	environments := NewEnvironmentRepository(pool)
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	production := newEnvironment(t, pool, user.Id, checkout.Id, "production")
	newEnvironment(t, pool, user.Id, checkout.Id, "staging")
	newEnvironment(t, pool, user.Id, search.Id, "production")

	duplicate := domain.Environment{ProjectId: checkout.Id, Key: "production", Name: "Production", CreatedBy: user.Id, CreatedAt: time.Now().UTC()}
	if _, err := environments.Create(ctx, duplicate); !errors.Is(err, domain.ErrEnvironmentKeyTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrEnvironmentKeyTaken)
	}

	found, err := environments.FindByProject(ctx, checkout.Id)
	if err != nil || len(found) != 2 || found[0].Key != "production" || found[1].Key != "staging" {
		t.Fatalf("FindByProject = %+v, %v, want production and staging", found, err)
	}

	moved := production
	moved.ProjectId, moved.Name, moved.UpdatedBy = search.Id, "Live", &user.Id
	if _, err := environments.Update(ctx, moved); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := environments.Delete(ctx, search.Id, production.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	production.Name, production.UpdatedBy = "Live", &user.Id
	updated, err := environments.Update(ctx, production)
	if err != nil || updated.Name != "Live" || updated.Key != "production" {
		t.Fatalf("Update = %+v, %v, want the new name and the original key", updated, err)
	}

	if _, err := environments.Delete(ctx, checkout.Id, production.Id, user.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := environments.Create(ctx, duplicate); err != nil {
		t.Fatalf("Create after Delete: %v, want the key free again", err)
	}

	if err := environments.DeleteByProject(ctx, checkout.Id, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if found, _ := environments.FindByProject(ctx, checkout.Id); len(found) != 0 {
		t.Fatalf("FindByProject after DeleteByProject = %+v, want none", found)
	}
	if found, _ := environments.FindByProject(ctx, search.Id); len(found) != 1 {
		t.Fatalf("other project FindByProject = %+v, want its environment untouched", found)
	}
}

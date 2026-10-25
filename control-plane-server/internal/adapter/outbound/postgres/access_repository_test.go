package postgres

import (
	"cmp"
	"context"
	"errors"
	"reflect"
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

func roleGrants(subjectType domain.SubjectType, subjectId uint64, role string, permissions ...string) []domain.Grant {
	grants := make([]domain.Grant, 0, len(permissions))
	for _, permission := range permissions {
		grants = append(grants, domain.Grant{SubjectType: subjectType, SubjectId: subjectId, Role: role, Permission: permission, Effect: domain.ALLOW})
	}
	return grants
}

func sameGrants(got []domain.Grant, want []domain.Grant) bool {
	compare := func(a, b domain.Grant) int {
		return cmp.Or(cmp.Compare(a.SubjectType, b.SubjectType), cmp.Compare(a.SubjectId, b.SubjectId), cmp.Compare(a.Permission, b.Permission), cmp.Compare(a.Effect, b.Effect))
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

func TestPermissionRepository_FindAll(t *testing.T) {
	permissions, err := NewPermissionRepository(newTestPool(t)).FindAll(context.Background())
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	names := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		names = append(names, permission.Name)
	}
	want := []string{domain.ProjectRead, domain.ProjectUpdate, domain.ProjectDelete, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.EnvironmentDelete, domain.MemberInvite, domain.MemberUpdate, domain.MemberRemove, domain.ApiKeyRead, domain.ApiKeyCreate, domain.ApiKeyRevoke, domain.EnvironmentRead, domain.FlagCreate, domain.FlagUpdate, domain.FlagDelete}
	if !slices.Equal(names, want) {
		t.Fatalf("FindAll names = %v, want %v in id order", names, want)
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
	addOverride(t, pool, user.Id, domain.FlagDelete, domain.DENY, domain.ENVIRONMENT, production.Id)

	access := NewAccessRepository(pool)
	owner := []string{domain.ProjectRead, domain.ProjectUpdate, domain.ProjectDelete, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.EnvironmentDelete, domain.MemberInvite, domain.MemberUpdate, domain.MemberRemove, domain.ApiKeyRead, domain.ApiKeyCreate, domain.ApiKeyRevoke, domain.EnvironmentRead, domain.FlagCreate, domain.FlagUpdate, domain.FlagDelete}
	projectOnly := roleGrants(domain.PROJECT, checkout.Id, domain.ViewerRole, domain.ProjectRead, domain.EnvironmentRead)
	withEnvironment := slices.Concat(roleGrants(domain.ENVIRONMENT, production.Id, domain.OwnerRole, owner...), projectOnly, []domain.Grant{
		{SubjectType: domain.ENVIRONMENT, SubjectId: production.Id, Permission: domain.FlagDelete, Effect: domain.DENY, Override: true},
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
	if got, _ := access.FindGrants(ctx, user.Id, search.Id, elsewhere.Id); !sameGrants(got, roleGrants(domain.ENVIRONMENT, elsewhere.Id, domain.OwnerRole, owner...)) {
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
	staging := newEnvironment(t, pool, alice.Id, checkout.Id, "staging")
	retired := newEnvironment(t, pool, alice.Id, checkout.Id, "retired")
	search := newProject(t, pool, alice.Id, "Search")
	archived := newProject(t, pool, alice.Id, "Archived")
	billing := newProject(t, pool, bob.Id, "Billing")
	billingProduction := newEnvironment(t, pool, bob.Id, billing.Id, "production")

	assignRole(t, pool, alice.Id, domain.ViewerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.ENVIRONMENT, production.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.ENVIRONMENT, retired.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.PROJECT, search.Id)
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, archived.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.ENVIRONMENT, billingProduction.Id)
	assignRole(t, pool, bob.Id, domain.OwnerRole, domain.PROJECT, billing.Id)
	addOverride(t, pool, alice.Id, domain.MemberInvite, domain.ALLOW, domain.PROJECT, checkout.Id)
	addOverride(t, pool, alice.Id, domain.FlagDelete, domain.DENY, domain.ENVIRONMENT, production.Id)
	addOverride(t, pool, alice.Id, domain.FlagUpdate, domain.ALLOW, domain.ENVIRONMENT, staging.Id)
	if _, err := NewProjectRepository(pool).Delete(ctx, archived.Id, alice.Id); err != nil {
		t.Fatalf("Delete archived: %v", err)
	}
	if _, err := NewEnvironmentRepository(pool).Delete(ctx, checkout.Id, retired.Id, alice.Id); err != nil {
		t.Fatalf("Delete retired: %v", err)
	}

	access := NewAccessRepository(pool)
	got, err := access.FindProjectGrants(ctx, alice.Id, 0)
	if err != nil {
		t.Fatalf("FindProjectGrants: %v", err)
	}
	want := map[uint64][]domain.Grant{
		checkout.Id: slices.Concat(
			roleGrants(domain.PROJECT, checkout.Id, domain.ViewerRole, domain.ProjectRead, domain.EnvironmentRead),
			roleGrants(domain.ENVIRONMENT, production.Id, domain.EditorRole, domain.ProjectRead, domain.EnvironmentRead, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate),
			[]domain.Grant{
				{SubjectType: domain.PROJECT, SubjectId: checkout.Id, Permission: domain.MemberInvite, Effect: domain.ALLOW, Override: true},
				{SubjectType: domain.ENVIRONMENT, SubjectId: production.Id, Permission: domain.FlagDelete, Effect: domain.DENY, Override: true},
				{SubjectType: domain.ENVIRONMENT, SubjectId: staging.Id, Permission: domain.FlagUpdate, Effect: domain.ALLOW, Override: true},
			},
		),
		search.Id: roleGrants(domain.PROJECT, search.Id, domain.EditorRole, domain.ProjectRead, domain.EnvironmentRead, domain.EnvironmentCreate, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate),
	}
	if len(got) != len(want) {
		t.Fatalf("FindProjectGrants = %+v, want grants for projects %d and %d only", got, checkout.Id, search.Id)
	}
	for projectId, grants := range want {
		if !sameGrants(got[projectId], grants) {
			t.Fatalf("project %d grants = %+v, want %+v", projectId, got[projectId], grants)
		}
	}

	one, err := access.FindProjectGrants(ctx, alice.Id, checkout.Id)
	if err != nil || len(one) != 1 || !sameGrants(one[checkout.Id], want[checkout.Id]) {
		t.Fatalf("FindProjectGrants for project %d = %+v, %v, want its grants only", checkout.Id, one, err)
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
	want := []domain.Grant{{SubjectType: domain.PROJECT, SubjectId: project.Id, Role: "EMPTY", Effect: domain.ALLOW}}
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

	if got, err := environments.FindById(ctx, checkout.Id, production.Id); err != nil || got.Key != "production" {
		t.Fatalf("FindById = %+v, %v, want production", got, err)
	}
	if _, err := environments.FindById(ctx, search.Id, production.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another project err = %v, want %v", err, domain.ErrNotFound)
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
	if _, err := environments.FindById(ctx, checkout.Id, production.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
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

func createUser(t *testing.T, pool *pgxpool.Pool, email string) domain.User {
	t.Helper()
	user, err := NewUserRepository(pool).Create(context.Background(), newUser(email))
	if err != nil {
		t.Fatalf("Create %s: %v", email, err)
	}
	return user
}

func permissionId(t *testing.T, pool *pgxpool.Pool, name string) uint64 {
	t.Helper()
	permissions, err := NewPermissionRepository(pool).FindAll(context.Background())
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	for _, permission := range permissions {
		if permission.Name == name {
			return permission.Id
		}
	}
	t.Fatalf("no permission %s", name)
	return 0
}

func sameMembers(got []domain.Member, want []domain.Member) bool {
	got = slices.Clone(got)
	for i := range got {
		if got[i].JoinedAt.IsZero() {
			return false
		}
		got[i].JoinedAt = time.Time{}
	}
	return reflect.DeepEqual(got, want)
}

func TestAccessRepository_FindMembers(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob, carol := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com"), createUser(t, pool, "carol@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	staging := newEnvironment(t, pool, alice.Id, checkout.Id, "staging")
	newEnvironment(t, pool, alice.Id, checkout.Id, "development")
	retired := newEnvironment(t, pool, alice.Id, checkout.Id, "retired")
	search := newProject(t, pool, alice.Id, "Search")
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.ViewerRole, domain.ENVIRONMENT, production.Id)
	assignRole(t, pool, bob.Id, domain.ViewerRole, domain.ENVIRONMENT, retired.Id)
	assignRole(t, pool, carol.Id, domain.ViewerRole, domain.PROJECT, search.Id)
	addOverride(t, pool, bob.Id, domain.ProjectUpdate, domain.ALLOW, domain.PROJECT, checkout.Id)
	addOverride(t, pool, bob.Id, domain.EnvironmentCreate, domain.DENY, domain.PROJECT, checkout.Id)
	addOverride(t, pool, bob.Id, domain.FlagDelete, domain.DENY, domain.ENVIRONMENT, production.Id)
	addOverride(t, pool, bob.Id, domain.FlagUpdate, domain.ALLOW, domain.ENVIRONMENT, staging.Id)
	if _, err := NewEnvironmentRepository(pool).Delete(ctx, checkout.Id, retired.Id, alice.Id); err != nil {
		t.Fatalf("Delete retired: %v", err)
	}
	access := NewAccessRepository(pool)

	got, err := access.FindMembers(ctx, checkout.Id)
	if err != nil {
		t.Fatalf("FindMembers: %v", err)
	}
	want := []domain.Member{
		{UserId: alice.Id, Name: alice.Name, Email: alice.Email, Image: alice.Image, Role: domain.OwnerRole, Overrides: []domain.PermissionOverride{}, Environments: []domain.MemberEnvironment{}},
		{
			UserId: bob.Id, Name: bob.Name, Email: bob.Email, Image: bob.Image, Role: domain.EditorRole,
			Overrides: []domain.PermissionOverride{
				{PermissionId: permissionId(t, pool, domain.EnvironmentCreate), Permission: domain.EnvironmentCreate, Effect: domain.DENY},
				{PermissionId: permissionId(t, pool, domain.ProjectUpdate), Permission: domain.ProjectUpdate, Effect: domain.ALLOW},
			},
			Environments: []domain.MemberEnvironment{
				{EnvironmentId: production.Id, Role: new(domain.ViewerRole), Overrides: []domain.PermissionOverride{
					{PermissionId: permissionId(t, pool, domain.FlagDelete), Permission: domain.FlagDelete, Effect: domain.DENY},
				}},
				{EnvironmentId: staging.Id, Overrides: []domain.PermissionOverride{
					{PermissionId: permissionId(t, pool, domain.FlagUpdate), Permission: domain.FlagUpdate, Effect: domain.ALLOW},
				}},
			},
		},
	}
	if !sameMembers(got, want) {
		t.Fatalf("FindMembers = %+v, want %+v", got, want)
	}

	member, err := access.FindMember(ctx, checkout.Id, bob.Id)
	if err != nil || !sameMembers([]domain.Member{member}, want[1:]) {
		t.Fatalf("FindMember = %+v, %v, want %+v", member, err, want[1])
	}
	if _, err := access.FindMember(ctx, checkout.Id, carol.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindMember of another project's member err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository_UpdateRole(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	owner, err := NewRoleRepository(pool).FindByName(ctx, domain.OwnerRole)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	access := NewAccessRepository(pool)
	before, err := access.FindRole(ctx, bob.Id, domain.PROJECT, checkout.Id)
	if err != nil {
		t.Fatalf("FindRole: %v", err)
	}

	promote := domain.UserSubjectRole{UserId: bob.Id, RoleId: owner.Id, SubjectId: checkout.Id, SubjectType: domain.PROJECT, UpdatedBy: &alice.Id}
	updated, err := access.UpdateRole(ctx, promote)
	if err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}
	if updated.Id != before.Id || updated.RoleId != owner.Id || *updated.UpdatedBy != alice.Id || !updated.CreatedAt.Equal(before.CreatedAt) || updated.UpdatedAt == nil {
		t.Fatalf("UpdateRole = %+v, want row %d with role %d updated by %d and the same created_at", updated, before.Id, owner.Id, alice.Id)
	}

	promote.SubjectId = search.Id
	if _, err := access.UpdateRole(ctx, promote); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpdateRole on another project err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository_SetRole(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	assignRole(t, pool, bob.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	roles := NewRoleRepository(pool)
	viewer, err := roles.FindByName(ctx, domain.ViewerRole)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	editor, err := roles.FindByName(ctx, domain.EditorRole)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	access := NewAccessRepository(pool)

	set := func(roleId uint64) domain.UserSubjectRole {
		t.Helper()
		role, err := access.SetRole(ctx, domain.UserSubjectRole{
			UserId:      bob.Id,
			RoleId:      roleId,
			SubjectId:   production.Id,
			SubjectType: domain.ENVIRONMENT,
			CreatedBy:   alice.Id,
			CreatedAt:   time.Now().UTC(),
		})
		if err != nil {
			t.Fatalf("SetRole: %v", err)
		}
		return role
	}
	first := set(viewer.Id)
	if first.RoleId != viewer.Id || first.CreatedBy != alice.Id || first.UpdatedBy != nil {
		t.Fatalf("first SetRole = %+v, want a viewer role created by %d", first, alice.Id)
	}
	second := set(editor.Id)
	if second.Id != first.Id || second.RoleId != editor.Id || second.UpdatedBy == nil || *second.UpdatedBy != alice.Id {
		t.Fatalf("second SetRole = %+v, want row %d changed to the editor role by %d", second, first.Id, alice.Id)
	}

	if err := access.DeleteRole(ctx, bob.Id, domain.ENVIRONMENT, production.Id, alice.Id); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
	if _, err := access.FindRole(ctx, bob.Id, domain.ENVIRONMENT, production.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindRole after DeleteRole err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := access.FindRole(ctx, bob.Id, domain.PROJECT, checkout.Id); err != nil {
		t.Fatalf("project FindRole after DeleteRole: %v, want the project role untouched", err)
	}
	if err := access.DeleteRole(ctx, bob.Id, domain.ENVIRONMENT, production.Id, alice.Id); err != nil {
		t.Fatalf("second DeleteRole: %v, want no error", err)
	}

	if again := set(viewer.Id); again.Id == first.Id {
		t.Fatalf("SetRole after delete = %+v, want a new row", again)
	}
}

func TestAccessRepository_LockProjectOwners(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	editor, err := NewRoleRepository(pool).FindByName(ctx, domain.EditorRole)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	access := NewAccessRepository(pool)
	transactor := NewTransactor(pool)

	locked, release, demoted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		demoted <- transactor.WithinTx(ctx, func(ctx context.Context) error {
			_, err := access.LockProjectOwners(ctx, checkout.Id)
			close(locked)
			if err != nil {
				return err
			}
			<-release
			_, err = access.UpdateRole(ctx, domain.UserSubjectRole{UserId: alice.Id, RoleId: editor.Id, SubjectId: checkout.Id, SubjectType: domain.PROJECT, UpdatedBy: &alice.Id})
			return err
		})
	}()
	<-locked

	type lockResult struct {
		owners []domain.UserSubjectRole
		err    error
	}
	results := make(chan lockResult, 1)
	go func() {
		_ = transactor.WithinTx(ctx, func(ctx context.Context) error {
			owners, err := access.LockProjectOwners(ctx, checkout.Id)
			results <- lockResult{owners, err}
			return err
		})
	}()
	select {
	case result := <-results:
		close(release)
		t.Fatalf("LockProjectOwners = %+v while another transaction held the lock, want it to wait", result)
	case <-time.After(200 * time.Millisecond):
	}

	close(release)
	if err := <-demoted; err != nil {
		t.Fatalf("demoting alice: %v", err)
	}
	result := <-results
	if result.err != nil || len(result.owners) != 1 || result.owners[0].UserId != bob.Id {
		t.Fatalf("LockProjectOwners after the demotion = %+v, want only bob", result)
	}
}

func TestAccessRepository_Overrides(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	addOverride(t, pool, bob.Id, domain.FlagDelete, domain.DENY, domain.ENVIRONMENT, production.Id)
	access := NewAccessRepository(pool)
	projectUpdate, memberInvite := permissionId(t, pool, domain.ProjectUpdate), permissionId(t, pool, domain.MemberInvite)

	set := func(permissionId uint64, effect domain.Effect) domain.UserPermissionOverride {
		t.Helper()
		override, err := access.SetOverride(ctx, domain.UserPermissionOverride{
			UserId:       bob.Id,
			PermissionId: permissionId,
			Effect:       effect,
			SubjectType:  domain.PROJECT,
			SubjectId:    checkout.Id,
			CreatedBy:    alice.Id,
			CreatedAt:    time.Now().UTC(),
		})
		if err != nil {
			t.Fatalf("SetOverride: %v", err)
		}
		return override
	}
	first := set(projectUpdate, domain.ALLOW)
	second := set(projectUpdate, domain.DENY)
	if second.Id != first.Id || second.Effect != domain.DENY || second.UpdatedBy == nil || *second.UpdatedBy != alice.Id {
		t.Fatalf("second SetOverride = %+v, want row %d changed to DENY by %d", second, first.Id, alice.Id)
	}
	set(memberInvite, domain.ALLOW)

	err := access.DeleteOverrides(ctx, bob.Id, domain.PROJECT, checkout.Id, []uint64{projectUpdate, permissionId(t, pool, domain.MemberRemove)}, alice.Id)
	if err != nil {
		t.Fatalf("DeleteOverrides: %v", err)
	}
	member, err := access.FindMember(ctx, checkout.Id, bob.Id)
	want := []domain.PermissionOverride{{PermissionId: memberInvite, Permission: domain.MemberInvite, Effect: domain.ALLOW}}
	if err != nil || !reflect.DeepEqual(member.Overrides, want) {
		t.Fatalf("overrides after DeleteOverrides = %+v, %v, want %+v", member.Overrides, err, want)
	}
	grants, err := access.FindGrants(ctx, bob.Id, checkout.Id, production.Id)
	environmentDeny := domain.Grant{SubjectType: domain.ENVIRONMENT, SubjectId: production.Id, Permission: domain.FlagDelete, Effect: domain.DENY, Override: true}
	if err != nil || !slices.Contains(grants, environmentDeny) {
		t.Fatalf("FindGrants = %+v, %v, want the environment override untouched", grants, err)
	}

	if again := set(projectUpdate, domain.ALLOW); again.Id == first.Id {
		t.Fatalf("SetOverride after delete = %+v, want a new row", again)
	}
}

func TestAccessRepository_DeleteMemberAccess(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	search := newProject(t, pool, alice.Id, "Search")
	assignRole(t, pool, alice.Id, domain.OwnerRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, alice.Id, domain.EditorRole, domain.ENVIRONMENT, production.Id)
	addOverride(t, pool, alice.Id, domain.ProjectDelete, domain.DENY, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.EditorRole, domain.PROJECT, checkout.Id)
	assignRole(t, pool, bob.Id, domain.OwnerRole, domain.ENVIRONMENT, production.Id)
	addOverride(t, pool, bob.Id, domain.ProjectUpdate, domain.ALLOW, domain.PROJECT, checkout.Id)
	addOverride(t, pool, bob.Id, domain.FlagDelete, domain.DENY, domain.ENVIRONMENT, production.Id)
	assignRole(t, pool, bob.Id, domain.ViewerRole, domain.PROJECT, search.Id)
	addOverride(t, pool, bob.Id, domain.ProjectUpdate, domain.ALLOW, domain.PROJECT, search.Id)
	access := NewAccessRepository(pool)
	aliceBefore, _ := access.FindGrants(ctx, alice.Id, checkout.Id, production.Id)
	searchBefore, _ := access.FindGrants(ctx, bob.Id, search.Id, 0)

	if err := access.DeleteMemberAccess(ctx, checkout.Id, bob.Id, alice.Id); err != nil {
		t.Fatalf("DeleteMemberAccess: %v", err)
	}
	if got, _ := access.FindGrants(ctx, bob.Id, checkout.Id, production.Id); len(got) != 0 {
		t.Fatalf("bob's grants = %+v, want none", got)
	}
	var deleted int
	err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM user_subject_roles WHERE user_id = $1 AND is_deleted AND updated_by = $2)
			+ (SELECT count(*) FROM user_permission_overrides WHERE user_id = $1 AND is_deleted AND updated_by = $2)`,
		bob.Id, alice.Id,
	).Scan(&deleted)
	if err != nil || deleted != 4 {
		t.Fatalf("rows deleted by alice = %d, %v, want bob's 2 roles and 2 overrides", deleted, err)
	}
	if got, _ := access.FindGrants(ctx, alice.Id, checkout.Id, production.Id); !sameGrants(got, aliceBefore) {
		t.Fatalf("alice's grants = %+v, want them untouched", got)
	}
	if got, _ := access.FindGrants(ctx, bob.Id, search.Id, 0); !sameGrants(got, searchBefore) {
		t.Fatalf("bob's grants on another project = %+v, want them untouched", got)
	}
}

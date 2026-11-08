package postgres

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var (
	fullAccess   = document(statement(domain.ALLOW, []string{"*"}, "*"))
	editorAccess = document(statement(domain.ALLOW, []string{domain.ProjectRead, domain.EnvironmentCreate, domain.EnvironmentRead, domain.EnvironmentUpdate, domain.FlagCreate, domain.FlagUpdate, domain.AttributeManage, domain.RolloutStrategyManage, domain.SegmentManage}, "project/*"))
	viewerAccess = document(statement(domain.ALLOW, []string{domain.ProjectRead, domain.EnvironmentRead}, "project/*"))
)

func statement(effect domain.Effect, actions []string, resources ...string) domain.Statement {
	return domain.Statement{Effect: effect, Actions: actions, Resources: resources}
}

func document(statements ...domain.Statement) domain.PolicyDocument {
	return domain.PolicyDocument{Schema: domain.PolicySchema, Statements: statements}
}

func newProject(t *testing.T, pool *pgxpool.Pool, userId uint64, name string) domain.Project {
	t.Helper()
	ctx := context.Background()
	organization, err := NewOrganizationRepository(pool).Create(ctx, domain.Organization{Key: name, Name: name, CreatedBy: userId, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create organization: %v", err)
	}
	project, err := NewProjectRepository(pool).Create(ctx, domain.Project{Key: name, Name: name, OrganizationId: organization.Id, CreatedBy: userId, CreatedAt: time.Now().UTC()})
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

func createUser(t *testing.T, pool *pgxpool.Pool, email string) domain.User {
	t.Helper()
	user, err := NewUserRepository(pool).Create(context.Background(), newUser(email))
	if err != nil {
		t.Fatalf("Create %s: %v", email, err)
	}
	return user
}

func builtInRole(t *testing.T, pool *pgxpool.Pool, name string) domain.Role {
	t.Helper()
	role, err := NewRoleRepository(pool).FindByName(context.Background(), 0, name)
	if err != nil || role.ProjectId != nil {
		t.Fatalf("FindByName %s = %+v, %v, want the built-in role", name, role, err)
	}
	return role
}

func builtInPolicy(t *testing.T, pool *pgxpool.Pool, name string) domain.Policy {
	t.Helper()
	policy, err := NewPolicyRepository(pool).FindByName(context.Background(), 0, name)
	if err != nil || policy.ProjectId != nil {
		t.Fatalf("FindByName %s = %+v, %v, want the built-in policy", name, policy, err)
	}
	return policy
}

func addMember(t *testing.T, pool *pgxpool.Pool, projectId uint64, userId uint64, roleIds ...uint64) domain.ProjectMember {
	t.Helper()
	ctx := context.Background()
	access := NewAccessRepository(pool)
	member, err := access.CreateMember(ctx, domain.ProjectMember{ProjectId: projectId, UserId: userId, CreatedBy: userId, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("CreateMember: %v", err)
	}
	if err := access.SetMemberRoles(ctx, member.Id, roleIds, userId, time.Now().UTC()); err != nil {
		t.Fatalf("SetMemberRoles: %v", err)
	}
	project, err := NewProjectRepository(pool).FindById(ctx, projectId)
	if err != nil {
		t.Fatalf("FindById project: %v", err)
	}
	organizationMember := domain.OrganizationMember{OrganizationId: project.OrganizationId, UserId: userId, Role: domain.MEMBER, CreatedBy: userId, CreatedAt: time.Now().UTC()}
	if _, err := NewOrganizationRepository(pool).CreateMemberIfAbsent(ctx, organizationMember); err != nil {
		t.Fatalf("CreateMemberIfAbsent: %v", err)
	}
	return member
}

func newPolicy(t *testing.T, pool *pgxpool.Pool, projectId uint64, userId uint64, name string, document domain.PolicyDocument) domain.Policy {
	t.Helper()
	policy, err := NewPolicyRepository(pool).Create(context.Background(), domain.Policy{
		ProjectId: &projectId,
		Name:      name,
		Document:  document,
		CreatedBy: &userId,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Create policy %s: %v", name, err)
	}
	return policy
}

func newRole(t *testing.T, pool *pgxpool.Pool, projectId uint64, userId uint64, name string, policyIds ...uint64) domain.Role {
	t.Helper()
	ctx := context.Background()
	roles := NewRoleRepository(pool)
	role, err := roles.Create(ctx, domain.Role{ProjectId: &projectId, Name: name, CreatedBy: &userId, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create role %s: %v", name, err)
	}
	if err := roles.SetPolicies(ctx, role.Id, policyIds, userId, time.Now().UTC()); err != nil {
		t.Fatalf("SetPolicies: %v", err)
	}
	return role
}

func memberRoles(t *testing.T, pool *pgxpool.Pool, memberId uint64) []domain.MemberRole {
	t.Helper()
	rows, err := queryAll(context.Background(), pool, toMemberRoleDomain, `
		SELECT id, member_id, role_id, is_deleted, created_by, updated_by, created_at, updated_at
		FROM member_roles WHERE member_id = $1 ORDER BY id`,
		memberId,
	)
	if err != nil {
		t.Fatalf("reading member_roles: %v", err)
	}
	return rows
}

func liveRoleIds(rows []domain.MemberRole) []uint64 {
	var ids []uint64
	for _, row := range rows {
		if !row.IsDeleted {
			ids = append(ids, row.RoleId)
		}
	}
	return ids
}

func TestActionRepository_FindAll(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	actions, err := NewActionRepository(pool).FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	names := make([]string, 0, len(actions))
	for _, action := range actions {
		names = append(names, action.Name)
	}
	slices.Sort(names)
	if want := slices.Sorted(maps.Keys(domain.ActionResourceTypes)); !slices.Equal(names, want) {
		t.Fatalf("FindAll names = %v, want the catalog %v", names, want)
	}

	var memberUpdateDeleted bool
	if err := pool.QueryRow(ctx, `SELECT is_deleted FROM actions WHERE name = 'member:update'`).Scan(&memberUpdateDeleted); err != nil || !memberUpdateDeleted {
		t.Fatalf("member:update is_deleted = %v, %v, want it soft-deleted", memberUpdateDeleted, err)
	}
}

func TestAccessRepository_FindAccess(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	gone := newProject(t, pool, alice.Id, "Gone")
	owner, editor := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.EditorRole)

	release := document(statement(domain.ALLOW, []string{"flag:*"}, "project/*/environment/production"))
	releasePolicy := newPolicy(t, pool, search.Id, alice.Id, "Release", release)
	releaseRole := newRole(t, pool, search.Id, alice.Id, "Release manager", releasePolicy.Id)
	fakeOwner := newRole(t, pool, search.Id, alice.Id, domain.OwnerRole, releasePolicy.Id)
	inline := document(statement(domain.DENY, []string{domain.FlagDelete}, "*"))

	addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	addMember(t, pool, search.Id, alice.Id, editor.Id, releaseRole.Id)
	addMember(t, pool, gone.Id, alice.Id, owner.Id)
	addMember(t, pool, search.Id, bob.Id, fakeOwner.Id)
	access := NewAccessRepository(pool)
	if _, err := access.SetMemberPolicy(ctx, search.Id, alice.Id, 1, inline, alice.Id); err != nil {
		t.Fatalf("SetMemberPolicy: %v", err)
	}
	if _, err := NewProjectRepository(pool).Delete(ctx, gone.Id, alice.Id); err != nil {
		t.Fatalf("Delete project: %v", err)
	}

	wantCheckout := domain.Access{ProjectId: checkout.Id, ProjectKey: checkout.Key, Owner: true, Roles: []string{domain.OwnerRole}, Documents: []domain.PolicyDocument{fullAccess}}
	wantSearch := domain.Access{
		ProjectId:  search.Id,
		ProjectKey: search.Key,
		Roles:      []string{domain.EditorRole, "Release manager"},
		Documents:  []domain.PolicyDocument{editorAccess, release, inline},
	}

	one, err := access.FindProjectAccess(ctx, alice.Id, checkout.Id)
	if err != nil || !reflect.DeepEqual(one, wantCheckout) {
		t.Fatalf("FindProjectAccess = %+v, %v, want %+v", one, err, wantCheckout)
	}
	all, err := access.FindAccess(ctx, alice.Id)
	if err != nil || !reflect.DeepEqual(all, []domain.Access{wantCheckout, wantSearch}) {
		t.Fatalf("FindAccess = %+v, %v, want checkout and search without the deleted project", all, err)
	}
	if deleted, err := access.FindProjectAccess(ctx, alice.Id, gone.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindProjectAccess deleted project = %+v, %v, want %v", deleted, err, domain.ErrNotFound)
	}

	bobs, err := access.FindProjectAccess(ctx, bob.Id, search.Id)
	if err != nil || bobs.Owner || !slices.Equal(bobs.Roles, []string{domain.OwnerRole}) {
		t.Fatalf("FindProjectAccess with a custom role named OWNER = %+v, %v, want a member who is not an owner", bobs, err)
	}
	if outsider, err := access.FindProjectAccess(ctx, bob.Id, checkout.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindProjectAccess of a non-member = %+v, %v, want %v", outsider, err, domain.ErrNotFound)
	}

	if err := NewPolicyRepository(pool).Delete(ctx, search.Id, releasePolicy.Id, alice.Id); err != nil {
		t.Fatalf("Delete policy: %v", err)
	}
	if err := NewRoleRepository(pool).Delete(ctx, releaseRole.Id, alice.Id); err != nil {
		t.Fatalf("Delete role: %v", err)
	}
	afterDeletes, err := access.FindProjectAccess(ctx, alice.Id, search.Id)
	want := domain.Access{ProjectId: search.Id, ProjectKey: search.Key, Roles: []string{domain.EditorRole}, Documents: []domain.PolicyDocument{editorAccess, inline}}
	if err != nil || !reflect.DeepEqual(afterDeletes, want) {
		t.Fatalf("FindProjectAccess after deleting the custom role and policy = %+v, %v, want %+v", afterDeletes, err, want)
	}

	if err := access.DeleteMember(ctx, search.Id, alice.Id, 2, alice.Id); err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	if removed, err := access.FindProjectAccess(ctx, alice.Id, search.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindProjectAccess after DeleteMember = %+v, %v, want %v", removed, err, domain.ErrNotFound)
	}
}

func TestAccessRepository_FindTarget(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	carol, dave := createUser(t, pool, "carol@example.com"), createUser(t, pool, "dave@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	gone := newProject(t, pool, alice.Id, "Gone")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	staging := newEnvironment(t, pool, alice.Id, checkout.Id, "staging")
	elsewhere := newEnvironment(t, pool, alice.Id, search.Id, "production")
	owner, editor := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.EditorRole)
	inline := document(statement(domain.DENY, []string{domain.FlagDelete}, "*"))

	addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	addMember(t, pool, gone.Id, alice.Id, owner.Id)
	addMember(t, pool, checkout.Id, bob.Id, editor.Id)
	access := NewAccessRepository(pool)
	if _, err := access.SetMemberPolicy(ctx, checkout.Id, bob.Id, 1, inline, alice.Id); err != nil {
		t.Fatalf("SetMemberPolicy: %v", err)
	}
	organizations := NewOrganizationRepository(pool)
	for user, role := range map[uint64]domain.OrganizationRole{carol.Id: domain.MEMBER, dave.Id: domain.ADMIN} {
		member := domain.OrganizationMember{OrganizationId: checkout.OrganizationId, UserId: user, Role: role, CreatedBy: alice.Id, CreatedAt: time.Now().UTC()}
		if _, err := organizations.CreateMemberIfAbsent(ctx, member); err != nil {
			t.Fatalf("CreateMemberIfAbsent: %v", err)
		}
	}
	if _, err := NewEnvironmentRepository(pool).Delete(ctx, checkout.Id, staging.Id, alice.Id); err != nil {
		t.Fatalf("Delete environment: %v", err)
	}
	if _, err := NewProjectRepository(pool).Delete(ctx, gone.Id, alice.Id); err != nil {
		t.Fatalf("Delete project: %v", err)
	}

	ownerAccess := domain.Access{ProjectId: checkout.Id, ProjectKey: checkout.Key, Owner: true, Roles: []string{domain.OwnerRole}, Documents: []domain.PolicyDocument{fullAccess}}
	want := domain.Target{Project: checkout, Environment: &production, Access: ownerAccess}
	if got, err := access.FindTarget(ctx, alice.Id, checkout.Key, production.Id); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("FindTarget in an environment = %+v, %v, want %+v", got, err, want)
	}
	want = domain.Target{Project: checkout, Access: ownerAccess}
	if got, err := access.FindTarget(ctx, alice.Id, checkout.Key, 0); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("FindTarget without an environment = %+v, %v, want %+v", got, err, want)
	}

	bobAccess := domain.Access{ProjectId: checkout.Id, ProjectKey: checkout.Key, Roles: []string{domain.EditorRole}, Documents: []domain.PolicyDocument{editorAccess, inline}}
	if got, err := access.FindTarget(ctx, bob.Id, checkout.Key, production.Id); err != nil || !reflect.DeepEqual(got.Access, bobAccess) {
		t.Fatalf("FindTarget of a member = %+v, %v, want access %+v", got, err, bobAccess)
	}
	adminAccess := domain.Access{ProjectId: checkout.Id, ProjectKey: checkout.Key, Owner: true, Roles: []string{}, Documents: []domain.PolicyDocument{}}
	if got, err := access.FindTarget(ctx, dave.Id, checkout.Key, 0); err != nil || !reflect.DeepEqual(got.Access, adminAccess) {
		t.Fatalf("FindTarget of an organization admin = %+v, %v, want access %+v", got, err, adminAccess)
	}

	missing := []struct {
		name          string
		userId        uint64
		projectKey    string
		environmentId uint64
	}{
		{"an unknown key", alice.Id, "checkout", 0},
		{"a deleted project", alice.Id, gone.Key, 0},
		{"a deleted environment", alice.Id, checkout.Key, staging.Id},
		{"another project's environment", alice.Id, checkout.Key, elsewhere.Id},
		{"an organization member outside the project", carol.Id, checkout.Key, 0},
		{"a user outside the organization", bob.Id, search.Key, 0},
	}
	for _, tt := range missing {
		if got, err := access.FindTarget(ctx, tt.userId, tt.projectKey, tt.environmentId); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("FindTarget of %s = %+v, %v, want %v", tt.name, got, err, domain.ErrNotFound)
		}
	}
}

func TestAccessRepository_FindProjectTarget(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	gone := newProject(t, pool, alice.Id, "Gone")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	staging := newEnvironment(t, pool, alice.Id, checkout.Id, "staging")
	elsewhere := newEnvironment(t, pool, alice.Id, search.Id, "production")
	if _, err := NewEnvironmentRepository(pool).Delete(ctx, checkout.Id, staging.Id, alice.Id); err != nil {
		t.Fatalf("Delete environment: %v", err)
	}
	if _, err := NewProjectRepository(pool).Delete(ctx, gone.Id, alice.Id); err != nil {
		t.Fatalf("Delete project: %v", err)
	}
	access := NewAccessRepository(pool)

	noAccess := domain.Access{ProjectId: checkout.Id, ProjectKey: checkout.Key, Roles: []string{}, Documents: []domain.PolicyDocument{}}
	want := domain.Target{Project: checkout, Environment: &production, Access: noAccess}
	if got, err := access.FindProjectTarget(ctx, checkout.Key, production.Id); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("FindProjectTarget in an environment = %+v, %v, want %+v", got, err, want)
	}
	want = domain.Target{Project: checkout, Access: noAccess}
	if got, err := access.FindProjectTarget(ctx, checkout.Key, 0); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("FindProjectTarget without an environment = %+v, %v, want %+v", got, err, want)
	}

	missing := []struct {
		name          string
		projectKey    string
		environmentId uint64
	}{
		{"an unknown key", "checkout", 0},
		{"a deleted project", gone.Key, 0},
		{"a deleted environment", checkout.Key, staging.Id},
		{"another project's environment", checkout.Key, elsewhere.Id},
	}
	for _, tt := range missing {
		if got, err := access.FindProjectTarget(ctx, tt.projectKey, tt.environmentId); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("FindProjectTarget of %s = %+v, %v, want %v", tt.name, got, err, domain.ErrNotFound)
		}
	}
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
	search := newProject(t, pool, alice.Id, "Search")
	owner, viewer := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.ViewerRole)
	release := newRole(t, pool, checkout.Id, alice.Id, "Release manager")
	inline := document(statement(domain.ALLOW, []string{domain.FlagUpdate}, "project/*/environment/staging"))

	addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	bobMember := addMember(t, pool, checkout.Id, bob.Id, viewer.Id, release.Id)
	addMember(t, pool, search.Id, carol.Id, viewer.Id)
	access := NewAccessRepository(pool)
	if _, err := access.SetMemberPolicy(ctx, checkout.Id, bob.Id, 1, inline, alice.Id); err != nil {
		t.Fatalf("SetMemberPolicy: %v", err)
	}

	aliceWant := domain.Member{UserId: alice.Id, Name: "Alice", Email: "alice@example.com", Roles: []domain.RoleRef{{Id: owner.Id, Name: domain.OwnerRole}}, Version: 1}
	bobWant := domain.Member{
		UserId:  bob.Id,
		Name:    "Alice",
		Email:   "bob@example.com",
		Roles:   []domain.RoleRef{{Id: viewer.Id, Name: domain.ViewerRole}, {Id: release.Id, Name: "Release manager"}},
		Policy:  &inline,
		Version: 2,
	}
	members, err := items(access.FindMembers(ctx, checkout.Id, firstPage))
	if err != nil || !sameMembers(members, []domain.Member{aliceWant, bobWant}) {
		t.Fatalf("FindMembers = %+v, %v, want alice and bob in the order they joined", members, err)
	}
	if none, err := items(access.FindMembers(ctx, 999, firstPage)); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("FindMembers without members = %#v, %v, want an empty slice", none, err)
	}

	found, err := access.FindMember(ctx, checkout.Id, bob.Id)
	if err != nil || !sameMembers([]domain.Member{found}, []domain.Member{bobWant}) {
		t.Fatalf("FindMember = %+v, %v, want %+v", found, err, bobWant)
	}
	if !found.JoinedAt.Equal(bobMember.CreatedAt) {
		t.Fatalf("FindMember joined_at = %v, want the membership's created_at %v", found.JoinedAt, bobMember.CreatedAt)
	}
	if _, err := access.FindMember(ctx, checkout.Id, carol.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindMember of another project's member err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := NewRoleRepository(pool).Delete(ctx, release.Id, alice.Id); err != nil {
		t.Fatalf("Delete role: %v", err)
	}
	found, err = access.FindMember(ctx, checkout.Id, bob.Id)
	if err != nil || !slices.Equal(found.Roles, []domain.RoleRef{{Id: viewer.Id, Name: domain.ViewerRole}}) {
		t.Fatalf("FindMember after deleting a role = %+v, %v, want only the viewer role", found, err)
	}
}

func TestAccessRepository_CreateMember(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	access := NewAccessRepository(pool)
	now := time.Now().UTC()

	created, err := access.CreateMember(ctx, domain.ProjectMember{ProjectId: checkout.Id, UserId: alice.Id, CreatedBy: alice.Id, CreatedAt: now})
	if err != nil || created.Id == 0 || created.ProjectId != checkout.Id || created.UserId != alice.Id || created.Policy != nil || created.IsDeleted {
		t.Fatalf("CreateMember = %+v, %v", created, err)
	}
	if _, err := access.CreateMember(ctx, domain.ProjectMember{ProjectId: checkout.Id, UserId: alice.Id, CreatedBy: alice.Id, CreatedAt: now}); !errors.Is(err, domain.ErrAlreadyMember) {
		t.Fatalf("duplicate CreateMember err = %v, want %v", err, domain.ErrAlreadyMember)
	}
	if _, err := access.CreateMember(ctx, domain.ProjectMember{ProjectId: search.Id, UserId: alice.Id, CreatedBy: alice.Id, CreatedAt: now}); err != nil {
		t.Fatalf("CreateMember in another project: %v", err)
	}

	found, err := access.FindProjectMember(ctx, checkout.Id, alice.Id)
	if err != nil || found.Id != created.Id {
		t.Fatalf("FindProjectMember = %+v, %v, want member %d", found, err, created.Id)
	}
	if _, err := access.FindProjectMember(ctx, checkout.Id, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindProjectMember of a non-member err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := access.DeleteMember(ctx, checkout.Id, alice.Id, 1, alice.Id); err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	if _, err := access.FindProjectMember(ctx, checkout.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindProjectMember after DeleteMember err = %v, want %v", err, domain.ErrNotFound)
	}
	if again, err := access.CreateMember(ctx, domain.ProjectMember{ProjectId: checkout.Id, UserId: alice.Id, CreatedBy: alice.Id, CreatedAt: now}); err != nil || again.Id == created.Id {
		t.Fatalf("CreateMember after DeleteMember = %+v, %v, want a new membership", again, err)
	}
}

func TestAccessRepository_SetMemberRoles(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	owner, editor, viewer := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.EditorRole), builtInRole(t, pool, domain.ViewerRole)
	member := addMember(t, pool, checkout.Id, alice.Id, owner.Id, editor.Id)
	access := NewAccessRepository(pool)

	before := memberRoles(t, pool, member.Id)
	if !slices.Equal(liveRoleIds(before), []uint64{owner.Id, editor.Id}) {
		t.Fatalf("member_roles = %+v, want owner and editor", before)
	}

	if err := access.SetMemberRoles(ctx, member.Id, []uint64{editor.Id, viewer.Id}, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetMemberRoles: %v", err)
	}
	after := memberRoles(t, pool, member.Id)
	if len(after) != 3 || !slices.Equal(liveRoleIds(after), []uint64{editor.Id, viewer.Id}) {
		t.Fatalf("member_roles after the diff = %+v, want owner removed, editor kept and viewer added", after)
	}
	if removed := after[0]; !removed.IsDeleted || removed.UpdatedBy == nil || *removed.UpdatedBy != bob.Id {
		t.Fatalf("removed owner row = %+v, want it soft-deleted by bob", removed)
	}
	if kept := after[1]; kept.Id != before[1].Id || !kept.CreatedAt.Equal(before[1].CreatedAt) || kept.IsDeleted || kept.UpdatedAt != nil {
		t.Fatalf("kept editor row = %+v, want row %+v untouched", kept, before[1])
	}
	if added := after[2]; added.RoleId != viewer.Id || added.CreatedBy != bob.Id {
		t.Fatalf("added viewer row = %+v, want it created by bob", added)
	}

	if err := access.SetMemberRoles(ctx, member.Id, nil, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetMemberRoles nil: %v", err)
	}
	if live := liveRoleIds(memberRoles(t, pool, member.Id)); len(live) != 0 {
		t.Fatalf("live roles after SetMemberRoles nil = %v, want none", live)
	}
	if err := access.SetMemberRoles(ctx, member.Id, []uint64{viewer.Id}, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetMemberRoles viewer: %v", err)
	}
	if err := access.SetMemberRoles(ctx, member.Id, []uint64{}, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetMemberRoles empty: %v", err)
	}
	if live := liveRoleIds(memberRoles(t, pool, member.Id)); len(live) != 0 {
		t.Fatalf("live roles after SetMemberRoles empty = %v, want none", live)
	}
}

func TestAccessRepository_SetMemberPolicy(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	addMember(t, pool, checkout.Id, alice.Id, builtInRole(t, pool, domain.ViewerRole).Id)
	access := NewAccessRepository(pool)
	inline := document(
		statement(domain.ALLOW, []string{domain.FlagUpdate, domain.FlagCreate}, "project/*/environment/staging", "project/*/environment/dev-*"),
		statement(domain.DENY, []string{"*"}, "project/Checkout/environment/production"),
	)

	set, err := access.SetMemberPolicy(ctx, checkout.Id, alice.Id, 1, inline, bob.Id)
	if err != nil || set.Policy == nil || !reflect.DeepEqual(*set.Policy, inline) || set.Version != 2 || set.UpdatedBy == nil || *set.UpdatedBy != bob.Id {
		t.Fatalf("SetMemberPolicy = %+v, %v, want the inline policy set by bob at version 2", set, err)
	}
	found, err := access.FindProjectMember(ctx, checkout.Id, alice.Id)
	if err != nil || found.Policy == nil || !reflect.DeepEqual(*found.Policy, inline) || found.Version != 2 {
		t.Fatalf("FindProjectMember = %+v, %v, want the inline policy to round-trip at version 2", found, err)
	}
	if _, err := access.SetMemberPolicy(ctx, checkout.Id, alice.Id, 1, inline, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetMemberPolicy at a stale version err = %v, want %v", err, domain.ErrNotFound)
	}

	cleared, err := access.RemoveMemberPolicy(ctx, checkout.Id, alice.Id, bob.Id)
	if err != nil || cleared.Policy != nil || cleared.Version != 3 {
		t.Fatalf("RemoveMemberPolicy = %+v, %v, want no policy at version 3", cleared, err)
	}
	if member, err := access.FindMember(ctx, checkout.Id, alice.Id); err != nil || member.Policy != nil || member.Version != 3 {
		t.Fatalf("FindMember after clearing = %+v, %v, want no policy at version 3", member, err)
	}
	if _, err := access.RemoveMemberPolicy(ctx, checkout.Id, alice.Id, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemoveMemberPolicy of a cleared policy err = %v, want %v", err, domain.ErrNotFound)
	}
	if member, err := access.FindMember(ctx, checkout.Id, alice.Id); err != nil || member.Version != 3 {
		t.Fatalf("FindMember after clearing twice = %+v, %v, want version 3", member, err)
	}
	carol := createUser(t, pool, "carol@example.com")
	addMember(t, pool, checkout.Id, carol.Id, builtInRole(t, pool, domain.ViewerRole).Id)
	if _, err := access.RemoveMemberPolicy(ctx, checkout.Id, carol.Id, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemoveMemberPolicy of a member who never had a policy err = %v, want %v", err, domain.ErrNotFound)
	}
	if member, err := access.FindMember(ctx, checkout.Id, carol.Id); err != nil || member.Version != 1 {
		t.Fatalf("FindMember of a member who never had a policy = %+v, %v, want version 1", member, err)
	}
	if _, err := access.SetMemberPolicy(ctx, checkout.Id, bob.Id, 1, inline, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetMemberPolicy of a non-member err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := access.RemoveMemberPolicy(ctx, checkout.Id, bob.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("RemoveMemberPolicy of a non-member err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository_BumpMemberVersion(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	addMember(t, pool, checkout.Id, alice.Id, builtInRole(t, pool, domain.ViewerRole).Id)
	access := NewAccessRepository(pool)

	bumped, err := access.BumpMemberVersion(ctx, checkout.Id, alice.Id, 1, bob.Id)
	if err != nil || bumped.Version != 2 || bumped.UpdatedBy == nil || *bumped.UpdatedBy != bob.Id {
		t.Fatalf("BumpMemberVersion = %+v, %v, want version 2 updated by bob", bumped, err)
	}
	if _, err := access.BumpMemberVersion(ctx, checkout.Id, alice.Id, 1, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("BumpMemberVersion at a stale version err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := access.BumpMemberVersion(ctx, checkout.Id, bob.Id, 1, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("BumpMemberVersion of a non-member err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestAccessRepository_LockProjectOwners(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob, carol := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com"), createUser(t, pool, "carol@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	owner, editor := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.EditorRole)
	aliceMember := addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	addMember(t, pool, checkout.Id, bob.Id, owner.Id)
	addMember(t, pool, checkout.Id, carol.Id, editor.Id)
	access := NewAccessRepository(pool)
	transactor := NewTransactor(pool)

	locked, release, demoted := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		demoted <- transactor.WithinTx(ctx, func(ctx context.Context) error {
			owners, err := access.LockProjectOwners(ctx, checkout.Id)
			close(locked)
			if err != nil {
				return err
			}
			if len(owners) != 2 {
				return errors.New("want alice and bob as owners")
			}
			<-release
			return access.SetMemberRoles(ctx, aliceMember.Id, []uint64{editor.Id}, alice.Id, time.Now().UTC())
		})
	}()
	<-locked

	type lockResult struct {
		owners []domain.ProjectMember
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

func TestAccessRepository_DeleteMembers(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	owner, viewer := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.ViewerRole)
	aliceCheckout := addMember(t, pool, checkout.Id, alice.Id, owner.Id)
	bobCheckout := addMember(t, pool, checkout.Id, bob.Id, viewer.Id)
	bobSearch := addMember(t, pool, search.Id, bob.Id, owner.Id)
	access := NewAccessRepository(pool)

	if err := access.DeleteMember(ctx, checkout.Id, bob.Id, 2, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("DeleteMember at a stale version err = %v, want %v", err, domain.ErrNotFound)
	}
	if rows := memberRoles(t, pool, bobCheckout.Id); len(rows) != 1 || rows[0].IsDeleted {
		t.Fatalf("member_roles after a stale DeleteMember = %+v, want them kept", rows)
	}
	if err := access.DeleteMember(ctx, checkout.Id, bob.Id, 1, alice.Id); err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	if _, err := access.FindMember(ctx, checkout.Id, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindMember after DeleteMember err = %v, want %v", err, domain.ErrNotFound)
	}
	if rows := memberRoles(t, pool, bobCheckout.Id); len(rows) != 1 || !rows[0].IsDeleted || *rows[0].UpdatedBy != alice.Id {
		t.Fatalf("member_roles after DeleteMember = %+v, want them soft-deleted by alice", rows)
	}
	if live := liveRoleIds(memberRoles(t, pool, aliceCheckout.Id)); !slices.Equal(live, []uint64{owner.Id}) {
		t.Fatalf("alice's roles after deleting bob = %v, want hers untouched", live)
	}

	if err := access.DeleteProjectMembers(ctx, checkout.Id, alice.Id); err != nil {
		t.Fatalf("DeleteProjectMembers: %v", err)
	}
	if members, err := items(access.FindMembers(ctx, checkout.Id, firstPage)); err != nil || len(members) != 0 {
		t.Fatalf("FindMembers after DeleteProjectMembers = %+v, %v, want none", members, err)
	}
	if live := liveRoleIds(memberRoles(t, pool, aliceCheckout.Id)); len(live) != 0 {
		t.Fatalf("alice's roles after DeleteProjectMembers = %v, want none", live)
	}
	if live := liveRoleIds(memberRoles(t, pool, bobSearch.Id)); !slices.Equal(live, []uint64{owner.Id}) {
		t.Fatalf("another project's member roles = %v, want them untouched", live)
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

	found, err := projects.FindByIds(ctx, []uint64{checkout.Id, 999})
	if err != nil || len(found) != 1 || found[0].Id != checkout.Id {
		t.Fatalf("FindByIds = %+v, %v, want only project %d", found, err, checkout.Id)
	}
	if none, err := projects.FindByIds(ctx, nil); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("FindByIds without ids = %#v, %v, want an empty slice", none, err)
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

	if locked, err := projects.LockById(ctx, checkout.Id); err != nil || locked.Id != checkout.Id {
		t.Fatalf("LockById = %+v, %v, want project %d", locked, err, checkout.Id)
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
	if _, err := projects.LockById(ctx, checkout.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("LockById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if found, _ := projects.FindByIds(ctx, []uint64{checkout.Id}); len(found) != 0 {
		t.Fatalf("FindByIds after Delete = %+v, want none", found)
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
	if found, err := environments.FindByProject(ctx, checkout.Id); err != nil || len(found) != 1 || found[0].Key != "staging" {
		t.Fatalf("FindByProject after Delete = %+v, %v, want only staging", found, err)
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

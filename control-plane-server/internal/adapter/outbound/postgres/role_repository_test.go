package postgres

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func rolePolicies(t *testing.T, pool *pgxpool.Pool, roleId uint64) []domain.RolePolicy {
	t.Helper()
	rows, err := queryAll(context.Background(), pool, toRolePolicyDomain, `
		SELECT id, role_id, policy_id, is_deleted, created_by, updated_by, created_at, updated_at
		FROM role_policies WHERE role_id = $1 ORDER BY id`,
		roleId,
	)
	if err != nil {
		t.Fatalf("reading role_policies: %v", err)
	}
	return rows
}

func roleIds(roles []domain.Role) []uint64 {
	ids := make([]uint64, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, role.Id)
	}
	slices.Sort(ids)
	return ids
}

func TestRoleRepository_BuiltIns(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	full, editor, viewer := builtInPolicy(t, pool, "Full access"), builtInPolicy(t, pool, "Editor access"), builtInPolicy(t, pool, "Viewer access")

	roles, err := items(NewRoleRepository(pool).FindByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(roles) != 3 {
		t.Fatalf("FindByProject = %+v, %v, want the three built-in roles", roles, err)
	}
	want := map[string][]domain.PolicyRef{
		domain.OwnerRole:  {{Id: full.Id, Name: full.Name}},
		domain.EditorRole: {{Id: editor.Id, Name: editor.Name}},
		domain.ViewerRole: {{Id: viewer.Id, Name: viewer.Name}},
	}
	for _, role := range roles {
		if role.ProjectId != nil || role.Description == nil || !reflect.DeepEqual(role.Policies, want[role.Name]) {
			t.Fatalf("built-in role = %+v, want %s with policies %+v", role, role.Name, want[role.Name])
		}
	}
	if _, err := NewRoleRepository(pool).FindByName(ctx, checkout.Id, "ADMIN"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByName ADMIN err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestRoleRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	roles := NewRoleRepository(pool)
	owner, viewer := builtInRole(t, pool, domain.OwnerRole), builtInRole(t, pool, domain.ViewerRole)
	release := newPolicy(t, pool, checkout.Id, alice.Id, "Release", editorAccess)
	viewerPolicy := builtInPolicy(t, pool, "Viewer access")

	created, err := roles.Create(ctx, domain.Role{
		ProjectId:   &checkout.Id,
		Name:        "Release manager",
		Description: new("Ships releases"),
		CreatedBy:   &alice.Id,
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil || created.Id == 0 || *created.ProjectId != checkout.Id || *created.Description != "Ships releases" || *created.CreatedBy != alice.Id {
		t.Fatalf("Create = %+v, %v", created, err)
	}
	other := newRole(t, pool, search.Id, alice.Id, "Release manager")
	if _, err := roles.Create(ctx, domain.Role{ProjectId: &checkout.Id, Name: "release MANAGER", CreatedAt: time.Now().UTC()}); !errors.Is(err, domain.ErrRoleNameTaken) {
		t.Fatalf("Create with a taken name err = %v, want %v", err, domain.ErrRoleNameTaken)
	}

	if byName, err := roles.FindByName(ctx, checkout.Id, "RELEASE manager"); err != nil || byName.Id != created.Id {
		t.Fatalf("FindByName in another case = %+v, %v, want role %d", byName, err, created.Id)
	}
	if byName, err := roles.FindByName(ctx, checkout.Id, "owner"); err != nil || byName.Id != owner.Id || byName.ProjectId != nil {
		t.Fatalf("FindByName of a built-in = %+v, %v, want role %d", byName, err, owner.Id)
	}

	shared, err := roles.FindByIdsForShare(ctx, checkout.Id, []uint64{created.Id, viewer.Id, other.Id, 999})
	if err != nil || !slices.Equal(roleIds(shared), []uint64{viewer.Id, created.Id}) {
		t.Fatalf("FindByIdsForShare = %+v, %v, want only the visible ids", shared, err)
	}
	if none, err := roles.FindByIdsForShare(ctx, checkout.Id, nil); err != nil || len(none) != 0 {
		t.Fatalf("FindByIdsForShare without ids = %+v, %v, want none", none, err)
	}

	if locked, err := roles.LockById(ctx, checkout.Id, created.Id); err != nil || locked.Id != created.Id {
		t.Fatalf("LockById = %+v, %v, want role %d", locked, err, created.Id)
	}
	if locked, err := roles.LockById(ctx, search.Id, owner.Id); err != nil || locked.ProjectId != nil {
		t.Fatalf("LockById of a built-in = %+v, %v, want the built-in", locked, err)
	}
	if _, err := roles.LockById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("LockById through another project err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := roles.SetPolicies(ctx, created.Id, []uint64{release.Id, viewerPolicy.Id}, alice.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetPolicies: %v", err)
	}
	before := rolePolicies(t, pool, created.Id)
	if err := roles.SetPolicies(ctx, created.Id, []uint64{viewerPolicy.Id}, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetPolicies diff: %v", err)
	}
	after := rolePolicies(t, pool, created.Id)
	if len(after) != 2 || !after[0].IsDeleted || *after[0].UpdatedBy != bob.Id || after[1].IsDeleted || after[1].Id != before[1].Id || after[1].UpdatedAt != nil {
		t.Fatalf("role_policies after the diff = %+v, want release detached by bob and the viewer row untouched", after)
	}

	found, err := roles.FindById(ctx, checkout.Id, created.Id)
	want := domain.RoleWithPolicies{
		Id:          created.Id,
		ProjectId:   &checkout.Id,
		Name:        "Release manager",
		Description: new("Ships releases"),
		Policies:    []domain.PolicyRef{{Id: viewerPolicy.Id, Name: "Viewer access"}},
		Version:     1,
		CreatedAt:   created.CreatedAt,
	}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Fatalf("FindById = %+v, %v, want %+v", found, err, want)
	}
	if _, err := roles.FindById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	listed, err := items(roles.FindByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(listed) != 4 || listed[3].Id != created.Id {
		t.Fatalf("FindByProject = %+v, %v, want the built-ins and Release manager, by id", listed, err)
	}

	updated, err := roles.Update(ctx, domain.Role{Id: created.Id, ProjectId: &checkout.Id, Name: "Shipper", Version: 1, UpdatedBy: &bob.Id})
	if err != nil || updated.Name != "Shipper" || updated.Description != nil || updated.Version != 2 || *updated.UpdatedBy != bob.Id || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new name and no description at version 2", updated, err)
	}
	if _, err := roles.Update(ctx, domain.Role{Id: created.Id, ProjectId: &checkout.Id, Name: "Stale", Version: 1}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update at a stale version err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := roles.Update(ctx, domain.Role{Id: created.Id, ProjectId: &search.Id, Name: "Moved", Version: 2}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := roles.Update(ctx, domain.Role{Id: viewer.Id, ProjectId: &checkout.Id, Name: "Reader", Version: 1}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update of a built-in err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := roles.SetPolicies(ctx, created.Id, nil, bob.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetPolicies nil: %v", err)
	}
	if detached, err := roles.FindById(ctx, checkout.Id, created.Id); err != nil || detached.Policies == nil || len(detached.Policies) != 0 {
		t.Fatalf("FindById after SetPolicies nil = %+v, %v, want an empty policy list", detached, err)
	}
}

func TestRoleRepository_Delete(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	roles := NewRoleRepository(pool)
	viewerPolicy := builtInPolicy(t, pool, "Viewer access")
	manager := newRole(t, pool, checkout.Id, alice.Id, "Release manager", viewerPolicy.Id)
	auditor := newRole(t, pool, checkout.Id, alice.Id, "Auditor", viewerPolicy.Id)
	other := newRole(t, pool, search.Id, alice.Id, "Release manager", viewerPolicy.Id)

	if err := roles.Delete(ctx, manager.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := roles.FindById(ctx, checkout.Id, manager.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if rows := rolePolicies(t, pool, manager.Id); len(rows) != 1 || !rows[0].IsDeleted || *rows[0].UpdatedBy != alice.Id {
		t.Fatalf("role_policies after Delete = %+v, want them soft-deleted by alice", rows)
	}
	if _, err := roles.Create(ctx, domain.Role{ProjectId: &checkout.Id, Name: "Release manager", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("Create after Delete: %v, want the name free again", err)
	}

	if err := roles.DeleteByProject(ctx, checkout.Id, alice.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if listed, err := items(roles.FindByProject(ctx, checkout.Id, firstPage)); err != nil || len(listed) != 3 || listed[0].ProjectId != nil {
		t.Fatalf("FindByProject after DeleteByProject = %+v, %v, want only the built-ins", listed, err)
	}
	if rows := rolePolicies(t, pool, auditor.Id); len(rows) != 1 || !rows[0].IsDeleted {
		t.Fatalf("role_policies after DeleteByProject = %+v, want them soft-deleted", rows)
	}
	if kept, err := roles.FindById(ctx, search.Id, other.Id); err != nil || len(kept.Policies) != 1 {
		t.Fatalf("another project's role = %+v, %v, want it kept with its policy", kept, err)
	}
	if builtIn := rolePolicies(t, pool, builtInRole(t, pool, domain.ViewerRole).Id); len(builtIn) != 1 || builtIn[0].IsDeleted {
		t.Fatalf("built-in role_policies after DeleteByProject = %+v, want them kept", builtIn)
	}
}

func TestRoleRepository_IsInUse(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	roles, invitations, access := NewRoleRepository(pool), NewInvitationRepository(pool), NewAccessRepository(pool)
	manager := newRole(t, pool, checkout.Id, alice.Id, "Release manager")
	now := time.Now().UTC()
	inUse := func(want bool, when string) {
		t.Helper()
		if got, err := roles.IsInUse(ctx, manager.Id, now); err != nil || got != want {
			t.Fatalf("IsInUse %s = %v, %v, want %v", when, got, err, want)
		}
	}
	invite := func(email string, expiresAt time.Time) domain.PendingInvitation {
		t.Helper()
		invitation, err := invitations.Create(ctx, domain.Invitation{
			ProjectId: checkout.Id,
			Email:     email,
			RoleId:    manager.Id,
			TokenHash: "hash-" + email,
			ExpiresAt: expiresAt,
			CreatedBy: alice.Id,
			CreatedAt: now,
		})
		if err != nil {
			t.Fatalf("Create invitation: %v", err)
		}
		return invitation
	}

	inUse(false, "unused")

	addMember(t, pool, checkout.Id, bob.Id, manager.Id)
	inUse(true, "with a member")
	if err := access.DeleteMember(ctx, checkout.Id, bob.Id, 1, alice.Id); err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	inUse(false, "after the member left")

	invite("expired@example.com", now.Add(-time.Minute))
	inUse(false, "with only an expired invitation")
	pending := invite("carol@example.com", now.Add(time.Hour))
	inUse(true, "with a pending invitation")
	if _, err := invitations.Accept(ctx, pending.Id, bob.Id, now); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	inUse(false, "after the invitation was accepted")
	revoked := invite("dave@example.com", now.Add(time.Hour))
	if _, err := invitations.Delete(ctx, checkout.Id, revoked.Id, alice.Id); err != nil {
		t.Fatalf("Delete invitation: %v", err)
	}
	inUse(false, "after the invitation was revoked")
}

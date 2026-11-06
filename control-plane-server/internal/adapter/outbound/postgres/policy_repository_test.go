package postgres

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func policyIds(policies []domain.Policy) []uint64 {
	ids := make([]uint64, 0, len(policies))
	for _, policy := range policies {
		ids = append(ids, policy.Id)
	}
	slices.Sort(ids)
	return ids
}

func TestPolicyRepository_BuiltIns(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")

	policies, err := items(NewPolicyRepository(pool).FindByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(policies) != 3 {
		t.Fatalf("FindByProject = %+v, %v, want the three built-in policies", policies, err)
	}
	want := map[string]domain.PolicyDocument{"Full access": fullAccess, "Editor access": editorAccess, "Viewer access": viewerAccess}
	for _, policy := range policies {
		if policy.ProjectId != nil || policy.Version != 1 || policy.Description == nil || !reflect.DeepEqual(policy.Document, want[policy.Name]) {
			t.Fatalf("built-in policy = %+v, want %s with document %+v", policy, policy.Name, want[policy.Name])
		}
	}
}

func TestPolicyRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice, bob := createUser(t, pool, "alice@example.com"), createUser(t, pool, "bob@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	policies := NewPolicyRepository(pool)
	viewer := builtInPolicy(t, pool, "Viewer access")
	release := document(
		statement(domain.ALLOW, []string{"flag:*", domain.EnvironmentRead}, "project/*/environment/production", "project/Checkout/environment/prod-*"),
		statement(domain.DENY, []string{domain.FlagDelete}, "*"),
	)

	created, err := policies.Create(ctx, domain.Policy{
		ProjectId:   &checkout.Id,
		Name:        "Release",
		Description: new("Ships releases"),
		Document:    release,
		CreatedBy:   &alice.Id,
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil || created.Id == 0 || *created.ProjectId != checkout.Id || created.Version != 1 || *created.Description != "Ships releases" || !reflect.DeepEqual(created.Document, release) {
		t.Fatalf("Create = %+v, %v", created, err)
	}
	other := newPolicy(t, pool, search.Id, alice.Id, "Release", viewerAccess)
	if _, err := policies.Create(ctx, domain.Policy{ProjectId: &checkout.Id, Name: "RELEASE", Document: release, CreatedAt: time.Now().UTC()}); !errors.Is(err, domain.ErrPolicyNameTaken) {
		t.Fatalf("Create with a taken name err = %v, want %v", err, domain.ErrPolicyNameTaken)
	}

	found, err := policies.FindById(ctx, checkout.Id, created.Id)
	if err != nil || !reflect.DeepEqual(found, created) {
		t.Fatalf("FindById = %+v, %v, want %+v", found, err, created)
	}
	if _, err := policies.FindById(ctx, search.Id, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if builtIn, err := policies.FindById(ctx, search.Id, viewer.Id); err != nil || builtIn.Name != "Viewer access" {
		t.Fatalf("FindById of a built-in = %+v, %v, want it visible from any project", builtIn, err)
	}

	listed, err := items(policies.FindByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(listed) != 4 || listed[3].Id != created.Id {
		t.Fatalf("FindByProject = %+v, %v, want the built-ins and Release, by id", listed, err)
	}

	if byName, err := policies.FindByName(ctx, checkout.Id, "release"); err != nil || byName.Id != created.Id {
		t.Fatalf("FindByName in another case = %+v, %v, want policy %d", byName, err, created.Id)
	}
	if byName, err := policies.FindByName(ctx, search.Id, "RELEASE"); err != nil || byName.Id != other.Id {
		t.Fatalf("FindByName in another project = %+v, %v, want policy %d", byName, err, other.Id)
	}
	if byName, err := policies.FindByName(ctx, checkout.Id, "full ACCESS"); err != nil || byName.ProjectId != nil {
		t.Fatalf("FindByName of a built-in = %+v, %v, want the built-in", byName, err)
	}
	if _, err := policies.FindByName(ctx, checkout.Id, "Missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByName missing err = %v, want %v", err, domain.ErrNotFound)
	}

	shared, err := policies.FindByIdsForShare(ctx, checkout.Id, []uint64{created.Id, viewer.Id, other.Id, 999})
	if err != nil || !slices.Equal(policyIds(shared), []uint64{viewer.Id, created.Id}) {
		t.Fatalf("FindByIdsForShare = %+v, %v, want only the visible ids", shared, err)
	}
	unlocked, err := policies.FindByIds(ctx, checkout.Id, []uint64{created.Id, viewer.Id, other.Id, 999})
	if err != nil || !slices.Equal(policyIds(unlocked), []uint64{viewer.Id, created.Id}) {
		t.Fatalf("FindByIds = %+v, %v, want only the visible ids", unlocked, err)
	}

	changed := document(statement(domain.ALLOW, []string{domain.FlagUpdate}, "project/*/environment/staging"))
	updated, err := policies.Update(ctx, domain.Policy{Id: created.Id, ProjectId: &checkout.Id, Name: "Staging", Document: changed, Version: 1, UpdatedBy: &bob.Id})
	if err != nil || updated.Version != 2 || updated.Name != "Staging" || updated.Description != nil || !reflect.DeepEqual(updated.Document, changed) ||
		*updated.UpdatedBy != bob.Id || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want version 2 with the new name, document and no description", updated, err)
	}
	if _, err := policies.Update(ctx, domain.Policy{Id: created.Id, ProjectId: &checkout.Id, Name: "Stale", Document: changed, Version: 1}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update with the stale version 1 err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := policies.Update(ctx, domain.Policy{Id: created.Id, ProjectId: &search.Id, Name: "Moved", Document: changed, Version: 2}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := policies.Update(ctx, domain.Policy{Id: viewer.Id, ProjectId: &checkout.Id, Name: "Viewer", Document: changed, Version: 1}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update of a built-in err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestPolicyRepository_Delete(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	policies, roles := NewPolicyRepository(pool), NewRoleRepository(pool)
	viewer := builtInPolicy(t, pool, "Viewer access")
	release := newPolicy(t, pool, checkout.Id, alice.Id, "Release", editorAccess)
	audit := newPolicy(t, pool, checkout.Id, alice.Id, "Audit", viewerAccess)
	other := newPolicy(t, pool, search.Id, alice.Id, "Release", viewerAccess)
	manager := newRole(t, pool, checkout.Id, alice.Id, "Release manager", release.Id, viewer.Id)
	otherManager := newRole(t, pool, search.Id, alice.Id, "Release manager", other.Id)

	if err := policies.Delete(ctx, search.Id, release.Id, alice.Id); err != nil {
		t.Fatalf("Delete through another project: %v", err)
	}
	if _, err := policies.FindById(ctx, checkout.Id, release.Id); err != nil {
		t.Fatalf("FindById after Delete through another project: %v, want the policy kept", err)
	}

	if err := policies.Delete(ctx, checkout.Id, release.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := policies.FindById(ctx, checkout.Id, release.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	role, err := roles.FindById(ctx, checkout.Id, manager.Id)
	if err != nil || !reflect.DeepEqual(role.Policies, []domain.PolicyRef{{Id: viewer.Id, Name: "Viewer access"}}) {
		t.Fatalf("role after deleting its policy = %+v, %v, want only the viewer policy attached", role, err)
	}
	if detached := rolePolicies(t, pool, manager.Id); len(detached) != 2 || !detached[0].IsDeleted || *detached[0].UpdatedBy != alice.Id {
		t.Fatalf("role_policies after Delete = %+v, want the release attachment soft-deleted by alice", detached)
	}
	if _, err := policies.Create(ctx, domain.Policy{ProjectId: &checkout.Id, Name: "Release", Document: editorAccess, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("Create after Delete: %v, want the name free again", err)
	}

	if err := policies.DeleteByProject(ctx, checkout.Id, alice.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if listed, err := items(policies.FindByProject(ctx, checkout.Id, firstPage)); err != nil || len(listed) != 3 || listed[0].ProjectId != nil {
		t.Fatalf("FindByProject after DeleteByProject = %+v, %v, want only the built-ins", listed, err)
	}
	if _, err := policies.FindById(ctx, checkout.Id, audit.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after DeleteByProject err = %v, want %v", err, domain.ErrNotFound)
	}
	if kept, err := roles.FindById(ctx, search.Id, otherManager.Id); err != nil || len(kept.Policies) != 1 || kept.Policies[0].Id != other.Id {
		t.Fatalf("another project's role = %+v, %v, want its policy kept", kept, err)
	}
	if builtIn, err := policies.FindById(ctx, search.Id, viewer.Id); err != nil || builtIn.IsDeleted {
		t.Fatalf("built-in after DeleteByProject = %+v, %v, want it kept", builtIn, err)
	}
}

func TestPolicyRepository_IsInUse(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	policies, roles := NewPolicyRepository(pool), NewRoleRepository(pool)
	release := newPolicy(t, pool, checkout.Id, alice.Id, "Release", editorAccess)
	inUse := func(want bool, when string) {
		t.Helper()
		if got, err := policies.IsInUse(ctx, release.Id); err != nil || got != want {
			t.Fatalf("IsInUse %s = %v, %v, want %v", when, got, err, want)
		}
	}

	if locked, err := policies.LockById(ctx, checkout.Id, release.Id); err != nil || locked.Id != release.Id {
		t.Fatalf("LockById = %+v, %v, want policy %d", locked, err, release.Id)
	}
	if _, err := policies.LockById(ctx, search.Id, release.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("LockById through another project err = %v, want %v", err, domain.ErrNotFound)
	}

	inUse(false, "unused")
	manager := newRole(t, pool, checkout.Id, alice.Id, "Release manager", release.Id)
	inUse(true, "held by a role")
	if err := roles.SetPolicies(ctx, manager.Id, nil, alice.Id, time.Now().UTC()); err != nil {
		t.Fatalf("SetPolicies: %v", err)
	}
	inUse(false, "after the role dropped it")
	auditor := newRole(t, pool, checkout.Id, alice.Id, "Auditor", release.Id)
	if err := roles.Delete(ctx, auditor.Id, alice.Id); err != nil {
		t.Fatalf("Delete role: %v", err)
	}
	inUse(false, "after the role holding it was deleted")
}

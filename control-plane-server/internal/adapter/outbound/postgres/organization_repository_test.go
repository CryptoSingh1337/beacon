package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func newOrganizationMember(t *testing.T, pool *pgxpool.Pool, organizationId uint64, userId uint64, role domain.OrganizationRole) {
	t.Helper()
	member := domain.OrganizationMember{OrganizationId: organizationId, UserId: userId, Role: role, CreatedBy: userId, CreatedAt: time.Now().UTC()}
	if err := NewOrganizationRepository(pool).CreateMember(context.Background(), member); err != nil {
		t.Fatalf("CreateMember %d: %v", userId, err)
	}
}

func TestFindByUser_JoinOrder(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	organizations := NewOrganizationRepository(pool)

	older, err := organizations.Create(ctx, domain.Organization{Key: "acme", Name: "Acme", CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create acme: %v", err)
	}
	personal, err := organizations.Create(ctx, domain.Organization{Key: "bob", Name: "Bob", CreatedBy: bob.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create bob: %v", err)
	}
	newOrganizationMember(t, pool, personal.Id, bob.Id, domain.OWNER)
	newOrganizationMember(t, pool, older.Id, bob.Id, domain.MEMBER)

	byUser, err := items(organizations.FindByUser(ctx, bob.Id, firstPage))
	if err != nil || len(byUser) != 2 || byUser[0].Id != personal.Id || byUser[1].Id != older.Id {
		t.Fatalf("FindByUser = %+v, %v, want bob's own organization, then the older one joined later", byUser, err)
	}
}

func TestOrganizationRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	organizations := NewOrganizationRepository(pool)

	created, err := organizations.Create(ctx, domain.Organization{Key: "acme", Name: "Acme", CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if found, err := organizations.FindByKey(ctx, "acme"); err != nil || found.Id != created.Id || found.Name != "Acme" {
		t.Fatalf("FindByKey = %+v, %v, want organization %d", found, err, created.Id)
	}
	updated, err := organizations.Update(ctx, domain.Organization{Id: created.Id, Name: "Acme Inc", UpdatedBy: &bob.Id})
	if err != nil || updated.Name != "Acme Inc" || *updated.UpdatedBy != bob.Id || updated.UpdatedAt == nil {
		t.Fatalf("Update = %+v, %v, want the new name updated by bob", updated, err)
	}

	newOrganizationMember(t, pool, created.Id, alice.Id, domain.OWNER)
	newOrganizationMember(t, pool, created.Id, bob.Id, domain.MEMBER)
	duplicate := domain.OrganizationMember{OrganizationId: created.Id, UserId: bob.Id, Role: domain.ADMIN, CreatedBy: alice.Id, CreatedAt: time.Now().UTC()}
	if err := organizations.CreateMember(ctx, duplicate); !errors.Is(err, domain.ErrAlreadyOrganizationMember) {
		t.Fatalf("duplicate CreateMember err = %v, want %v", err, domain.ErrAlreadyOrganizationMember)
	}
	if added, err := organizations.CreateMemberIfAbsent(ctx, duplicate); err != nil || added {
		t.Fatalf("CreateMemberIfAbsent = %v, %v, want false for an existing member", added, err)
	}
	if member, err := organizations.FindMember(ctx, created.Id, bob.Id); err != nil || member.Role != domain.MEMBER {
		t.Fatalf("FindMember = %+v, %v, want bob still a MEMBER", member, err)
	}

	byUser, err := items(organizations.FindByUser(ctx, bob.Id, firstPage))
	if err != nil || len(byUser) != 1 || byUser[0].Key != "acme" || byUser[0].Role != domain.MEMBER {
		t.Fatalf("FindByUser = %+v, %v, want acme as MEMBER", byUser, err)
	}
	members, err := items(organizations.FindMembers(ctx, created.Id, firstPage))
	if err != nil || len(members) != 2 || members[0].UserId != alice.Id || members[0].Role != domain.OWNER || members[1].Email != "bob@example.com" {
		t.Fatalf("FindMembers = %+v, %v, want alice the owner then bob", members, err)
	}

	if member, err := organizations.SetMemberRole(ctx, created.Id, bob.Id, domain.MEMBER, domain.OWNER, alice.Id); err != nil || member.Role != domain.OWNER || member.Email != "bob@example.com" {
		t.Fatalf("SetMemberRole = %+v, %v, want bob as OWNER", member, err)
	}
	if _, err := organizations.SetMemberRole(ctx, created.Id, 999, domain.MEMBER, domain.OWNER, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetMemberRole for a non-member err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := organizations.SetMemberRole(ctx, created.Id, bob.Id, domain.ADMIN, domain.MEMBER, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("SetMemberRole from a role bob no longer has err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := organizations.DeleteMember(ctx, created.Id, bob.Id, domain.ADMIN, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("DeleteMember with a role bob no longer has err = %v, want %v", err, domain.ErrNotFound)
	}
	if member, err := organizations.FindMember(ctx, created.Id, bob.Id); err != nil || member.Role != domain.OWNER {
		t.Fatalf("FindMember = %+v, %v, want bob kept as OWNER", member, err)
	}
	err = NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		owners, err := organizations.LockOwners(ctx, created.Id)
		if err != nil || len(owners) != 2 {
			t.Fatalf("LockOwners = %+v, %v, want both owners", owners, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}

	removed, err := organizations.DeleteMember(ctx, created.Id, bob.Id, domain.OWNER, alice.Id)
	if err != nil {
		t.Fatalf("DeleteMember: %v", err)
	}
	if removed.UserId != bob.Id || removed.Name != bob.Name || removed.Email != bob.Email {
		t.Fatalf("removed = %+v, want bob with his name and email", removed)
	}
	if _, err := organizations.FindMember(ctx, created.Id, bob.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindMember after DeleteMember err = %v, want %v", err, domain.ErrNotFound)
	}
	newOrganizationMember(t, pool, created.Id, bob.Id, domain.ADMIN)

	if err := organizations.DeleteMembers(ctx, created.Id, alice.Id); err != nil {
		t.Fatalf("DeleteMembers: %v", err)
	}
	if members, err := items(organizations.FindMembers(ctx, created.Id, firstPage)); err != nil || len(members) != 0 {
		t.Fatalf("FindMembers after DeleteMembers = %+v, %v, want none", members, err)
	}
	if _, err := organizations.Delete(ctx, created.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := organizations.FindById(ctx, created.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindById after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := organizations.Delete(ctx, created.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestOrganizationRepository_ByUser(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	carol := createUser(t, pool, "carol@example.com")
	organizations := NewOrganizationRepository(pool)
	projects := NewProjectRepository(pool)

	solo := newProject(t, pool, alice.Id, "solo")
	newOrganizationMember(t, pool, solo.OrganizationId, alice.Id, domain.OWNER)
	newOrganizationMember(t, pool, solo.OrganizationId, bob.Id, domain.ADMIN)
	newOrganizationMember(t, pool, solo.OrganizationId, carol.Id, domain.MEMBER)
	if _, err := projects.Create(ctx, domain.Project{Key: "solo-2", Name: "solo 2", OrganizationId: solo.OrganizationId, CreatedBy: alice.Id, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("Create project: %v", err)
	}
	gone, err := projects.Create(ctx, domain.Project{Key: "solo-3", Name: "solo 3", OrganizationId: solo.OrganizationId, CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}
	if _, err := projects.Delete(ctx, gone.Id, alice.Id); err != nil {
		t.Fatalf("Delete project: %v", err)
	}
	shared := newProject(t, pool, alice.Id, "shared")
	newOrganizationMember(t, pool, shared.OrganizationId, alice.Id, domain.OWNER)
	newOrganizationMember(t, pool, shared.OrganizationId, bob.Id, domain.OWNER)
	joined := newProject(t, pool, bob.Id, "joined")
	newOrganizationMember(t, pool, joined.OrganizationId, bob.Id, domain.OWNER)
	newOrganizationMember(t, pool, joined.OrganizationId, alice.Id, domain.ADMIN)
	empty, err := organizations.Create(ctx, domain.Organization{Key: "empty", Name: "Empty", CreatedBy: alice.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create empty: %v", err)
	}
	newOrganizationMember(t, pool, empty.Id, alice.Id, domain.OWNER)

	soleOwned, err := organizations.FindSoleOwnedByUser(ctx, alice.Id)
	want := []domain.OrganizationWithCounts{
		{Id: solo.OrganizationId, Key: "solo", Name: "solo", MemberCount: 3, ProjectCount: 2},
		{Id: empty.Id, Key: "empty", Name: "Empty", MemberCount: 1, ProjectCount: 0},
	}
	if err != nil || !slices.Equal(soleOwned, want) {
		t.Fatalf("FindSoleOwnedByUser = %+v, %v, want %+v", soleOwned, err, want)
	}
	if soleOwned, err := organizations.FindSoleOwnedByUser(ctx, carol.Id); err != nil || soleOwned == nil || len(soleOwned) != 0 {
		t.Fatalf("FindSoleOwnedByUser for a member = %+v, %v, want an empty list", soleOwned, err)
	}

	memberships, err := organizations.FindMembershipsByUser(ctx, alice.Id)
	var membershipOrganizations []uint64
	for _, membership := range memberships {
		membershipOrganizations = append(membershipOrganizations, membership.OrganizationId)
	}
	if err != nil || !slices.Equal(membershipOrganizations, []uint64{solo.OrganizationId, shared.OrganizationId, joined.OrganizationId, empty.Id}) {
		t.Fatalf("FindMembershipsByUser = %+v, %v, want alice's four memberships in join order", memberships, err)
	}

	err = NewTransactor(pool).WithinTx(ctx, func(ctx context.Context) error {
		owners, err := organizations.LockOwnersByUser(ctx, alice.Id)
		if err != nil {
			return err
		}
		var got [][2]uint64
		for _, owner := range owners {
			got = append(got, [2]uint64{owner.OrganizationId, owner.UserId})
		}
		want := [][2]uint64{{solo.OrganizationId, alice.Id}, {shared.OrganizationId, alice.Id}, {shared.OrganizationId, bob.Id}, {empty.Id, alice.Id}}
		if !slices.Equal(got, want) {
			t.Fatalf("LockOwnersByUser = %v, want the owners of the organizations alice owns: %v", got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}
}

func TestOrganizationInvitationRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	acme := newProject(t, pool, alice.Id, "acme").OrganizationId
	globex := newProject(t, pool, alice.Id, "globex").OrganizationId
	invitations := NewOrganizationInvitationRepository(pool)
	now := time.Now().UTC()
	invite := func(organizationId uint64, email string, tokenHash string) (domain.PendingOrganizationInvitation, error) {
		return invitations.Create(ctx, domain.OrganizationInvitation{
			OrganizationId: organizationId,
			Email:          email,
			Role:           domain.ADMIN,
			TokenHash:      tokenHash,
			ExpiresAt:      now.Add(time.Hour),
			CreatedBy:      alice.Id,
			CreatedAt:      now,
		})
	}

	created, err := invite(acme, "bob@example.com", "hash-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Organization != "acme" || created.Role != domain.ADMIN || created.InvitedBy != "Alice" {
		t.Fatalf("created = %+v, want acme as ADMIN invited by Alice", created)
	}
	if _, err := invite(acme, "BOB@example.com", "hash-2"); !errors.Is(err, domain.ErrInvitationPending) {
		t.Fatalf("second pending Create err = %v, want %v", err, domain.ErrInvitationPending)
	}
	if _, err := invite(globex, "bob@example.com", "hash-3"); err != nil {
		t.Fatalf("Create in another organization: %v", err)
	}

	pending, err := items(invitations.FindPendingByOrganization(ctx, acme, firstPage))
	if err != nil || len(pending) != 1 || pending[0].Id != created.Id {
		t.Fatalf("FindPendingByOrganization = %+v, %v, want invitation %d", pending, err, created.Id)
	}
	if found, err := invitations.FindPendingByTokenHash(ctx, "hash-1"); err != nil || found.Id != created.Id {
		t.Fatalf("FindPendingByTokenHash = %+v, %v", found, err)
	}
	if _, err := invitations.Accept(ctx, created.Id, alice.Id, now); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if _, err := invitations.FindPendingByTokenHash(ctx, "hash-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindPendingByTokenHash after Accept err = %v, want %v", err, domain.ErrNotFound)
	}

	resent, err := invite(acme, "bob@example.com", "hash-4")
	if err != nil {
		t.Fatalf("Create after Accept: %v", err)
	}
	if revoked, err := invitations.DeletePendingByEmail(ctx, acme, "Bob@Example.com", alice.Id); err != nil || !slices.Equal(revoked, []uint64{resent.Id}) {
		t.Fatalf("DeletePendingByEmail = %v, %v, want [%d]", revoked, err, resent.Id)
	}
	if _, err := invitations.Delete(ctx, acme, resent.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete after DeletePendingByEmail err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := invitations.DeleteByOrganization(ctx, globex, alice.Id); err != nil {
		t.Fatalf("DeleteByOrganization: %v", err)
	}
	if pending, err := items(invitations.FindPendingByOrganization(ctx, globex, firstPage)); err != nil || len(pending) != 0 {
		t.Fatalf("FindPendingByOrganization after DeleteByOrganization = %+v, %v, want none", pending, err)
	}
}

func TestFindProjectAccess_OrganizationRoles(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bob := createUser(t, pool, "bob@example.com")
	carol := createUser(t, pool, "carol@example.com")
	dave := createUser(t, pool, "dave@example.com")
	checkout := newProject(t, pool, alice.Id, "checkout")
	search := newProject(t, pool, alice.Id, "search")
	addMember(t, pool, checkout.Id, alice.Id, builtInRole(t, pool, domain.ViewerRole).Id)
	addMember(t, pool, search.Id, alice.Id, builtInRole(t, pool, domain.ViewerRole).Id)
	newOrganizationMember(t, pool, checkout.OrganizationId, bob.Id, domain.ADMIN)
	newOrganizationMember(t, pool, checkout.OrganizationId, carol.Id, domain.MEMBER)
	newOrganizationMember(t, pool, checkout.OrganizationId, dave.Id, domain.OWNER)
	access := NewAccessRepository(pool)

	for _, user := range []domain.User{bob, dave} {
		got, err := access.FindProjectAccess(ctx, user.Id, checkout.Id)
		if err != nil || !got.Owner || len(got.Roles) != 0 || len(got.Documents) != 0 {
			t.Fatalf("%s FindProjectAccess = %+v, %v, want owner access without roles", user.Email, got, err)
		}
		listed, err := items(access.FindOrganizationAccess(ctx, user.Id, checkout.OrganizationId, firstPage))
		if err != nil || len(listed) != 1 || listed[0].ProjectId != checkout.Id || !listed[0].Owner {
			t.Fatalf("%s FindOrganizationAccess = %+v, %v, want owner access on checkout", user.Email, listed, err)
		}
	}
	if listed, err := items(access.FindOrganizationAccess(ctx, alice.Id, checkout.OrganizationId, firstPage)); err != nil || len(listed) != 1 || listed[0].ProjectId != checkout.Id {
		t.Fatalf("FindOrganizationAccess = %+v, %v, want only checkout", listed, err)
	}
	if got, err := access.FindAccess(ctx, bob.Id); err != nil || len(got) != 1 || got[0].ProjectKey != "checkout" || !got[0].Owner {
		t.Fatalf("FindAccess = %+v, %v, want owner access on checkout", got, err)
	}

	if _, err := access.FindProjectAccess(ctx, carol.Id, checkout.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("organization MEMBER FindProjectAccess err = %v, want %v", err, domain.ErrNotFound)
	}
	if listed, err := items(access.FindOrganizationAccess(ctx, carol.Id, checkout.OrganizationId, firstPage)); err != nil || len(listed) != 0 {
		t.Fatalf("organization MEMBER FindOrganizationAccess = %+v, %v, want none", listed, err)
	}
	if got, err := access.FindProjectAccess(ctx, alice.Id, checkout.Id); err != nil || got.Owner || len(got.Roles) != 1 {
		t.Fatalf("project VIEWER FindProjectAccess = %+v, %v, want viewer access", got, err)
	}
}

func TestDeleteMembershipsInOrganization(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	viewer := builtInRole(t, pool, domain.ViewerRole).Id
	checkout := newProject(t, pool, alice.Id, "checkout")
	search := newProject(t, pool, alice.Id, "search")
	inCheckout := addMember(t, pool, checkout.Id, alice.Id, viewer)
	inSearch := addMember(t, pool, search.Id, alice.Id, viewer)
	access := NewAccessRepository(pool)

	if projectIds, err := access.DeleteMembershipsInOrganization(ctx, checkout.OrganizationId, alice.Id, alice.Id); err != nil || !slices.Equal(projectIds, []uint64{checkout.Id}) {
		t.Fatalf("DeleteMembershipsInOrganization = %v, %v, want [%d]", projectIds, err, checkout.Id)
	}
	if _, err := access.FindProjectMember(ctx, checkout.Id, alice.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("checkout membership err = %v, want %v", err, domain.ErrNotFound)
	}
	if roles := liveRoleIds(memberRoles(t, pool, inCheckout.Id)); len(roles) != 0 {
		t.Fatalf("checkout roles = %v, want none", roles)
	}
	if _, err := access.FindProjectMember(ctx, search.Id, alice.Id); err != nil {
		t.Fatalf("search membership: %v, want it kept", err)
	}
	if roles := liveRoleIds(memberRoles(t, pool, inSearch.Id)); len(roles) != 1 {
		t.Fatalf("search roles = %v, want the viewer role kept", roles)
	}
}

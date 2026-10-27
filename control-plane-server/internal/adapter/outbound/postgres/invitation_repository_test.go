package postgres

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestInvitationRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	user, err := NewUserRepository(pool).Create(ctx, newUser("alice@example.com"))
	if err != nil {
		t.Fatalf("Create user: %v", err)
	}
	editor, err := NewRoleRepository(pool).FindByName(ctx, 0, domain.EditorRole)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	checkout := newProject(t, pool, user.Id, "Checkout")
	search := newProject(t, pool, user.Id, "Search")
	invitations := NewInvitationRepository(pool)
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	invite := func(projectId uint64, email string, tokenHash string) domain.Invitation {
		return domain.Invitation{
			ProjectId: projectId,
			Email:     email,
			RoleId:    editor.Id,
			TokenHash: tokenHash,
			ExpiresAt: expiresAt,
			CreatedBy: user.Id,
			CreatedAt: time.Now().UTC(),
		}
	}

	bob, err := invitations.Create(ctx, invite(checkout.Id, "bob@example.com", "hash-bob"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := domain.PendingInvitation{Id: bob.Id, ProjectId: checkout.Id, Project: "Checkout", Email: "bob@example.com", RoleId: editor.Id, Role: domain.EditorRole, InvitedBy: "Alice"}
	got := bob
	got.ExpiresAt, got.CreatedAt = time.Time{}, time.Time{}
	if bob.Id == 0 || got != want || !bob.ExpiresAt.Equal(expiresAt) || bob.CreatedAt.IsZero() {
		t.Fatalf("Create = %+v, want %+v expiring at %v", bob, want, expiresAt)
	}
	if _, err := invitations.Create(ctx, invite(checkout.Id, "BOB@example.com", "hash-bob-2")); !errors.Is(err, domain.ErrInvitationPending) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrInvitationPending)
	}
	carol, err := invitations.Create(ctx, invite(checkout.Id, "carol@example.com", "hash-carol"))
	if err != nil {
		t.Fatalf("Create carol: %v", err)
	}
	if _, err := invitations.Create(ctx, invite(search.Id, "bob@example.com", "hash-bob-search")); err != nil {
		t.Fatalf("Create in another project: %v", err)
	}

	found, err := invitations.FindPendingByTokenHash(ctx, "hash-bob")
	if err != nil || found.Id != bob.Id || found.RoleId != editor.Id || found.Email != "bob@example.com" {
		t.Fatalf("FindPendingByTokenHash = %+v, %v, want invitation %d", found, err, bob.Id)
	}
	if _, err := invitations.FindPendingByTokenHash(ctx, "unknown"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindPendingByTokenHash unknown err = %v, want %v", err, domain.ErrNotFound)
	}

	accepted, err := invitations.Accept(ctx, bob.Id, user.Id, time.Now().UTC())
	if err != nil || accepted.AcceptedAt == nil || *accepted.UpdatedBy != user.Id || accepted.UpdatedAt == nil {
		t.Fatalf("Accept = %+v, %v, want accepted_at, updated_by and updated_at set", accepted, err)
	}
	if _, err := invitations.Accept(ctx, bob.Id, user.Id, time.Now().UTC()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Accept err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := invitations.FindPendingByTokenHash(ctx, "hash-bob"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindPendingByTokenHash after Accept err = %v, want %v", err, domain.ErrNotFound)
	}
	resent, err := invitations.Create(ctx, invite(checkout.Id, "bob@example.com", "hash-bob-3"))
	if err != nil {
		t.Fatalf("Create after Accept: %v, want the email free again", err)
	}

	pending, err := items(invitations.FindPendingByProject(ctx, checkout.Id, firstPage))
	if err != nil || len(pending) != 2 || pending[0].Id != carol.Id || pending[1].Email != "bob@example.com" {
		t.Fatalf("FindPendingByProject = %+v, %v, want carol and the new bob invitation", pending, err)
	}
	if none, err := items(invitations.FindPendingByProject(ctx, 999, firstPage)); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("FindPendingByProject without invitations = %#v, %v, want an empty slice", none, err)
	}

	if revoked, err := invitations.DeletePendingByEmail(ctx, checkout.Id, "Bob@Example.com", user.Id); err != nil || !slices.Equal(revoked, []uint64{resent.Id}) {
		t.Fatalf("DeletePendingByEmail = %v, %v, want [%d]", revoked, err, resent.Id)
	}
	if pending, _ := items(invitations.FindPendingByProject(ctx, checkout.Id, firstPage)); len(pending) != 1 || pending[0].Id != carol.Id {
		t.Fatalf("FindPendingByProject after DeletePendingByEmail = %+v, want only carol", pending)
	}

	if _, err := invitations.Delete(ctx, search.Id, carol.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete through another project err = %v, want %v", err, domain.ErrNotFound)
	}
	deleted, err := invitations.Delete(ctx, checkout.Id, carol.Id, user.Id)
	if err != nil || !deleted.IsDeleted || *deleted.UpdatedBy != user.Id {
		t.Fatalf("Delete = %+v, %v, want it deleted by user %d", deleted, err, user.Id)
	}
	if _, err := invitations.Delete(ctx, checkout.Id, carol.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := invitations.Delete(ctx, checkout.Id, bob.Id, user.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete accepted err = %v, want %v", err, domain.ErrNotFound)
	}

	if err := invitations.DeleteByProject(ctx, search.Id, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if pending, _ := items(invitations.FindPendingByProject(ctx, search.Id, firstPage)); len(pending) != 0 {
		t.Fatalf("FindPendingByProject after DeleteByProject = %+v, want none", pending)
	}
	if _, err := invitations.FindPendingByTokenHash(ctx, "hash-bob-search"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindPendingByTokenHash after DeleteByProject err = %v, want %v", err, domain.ErrNotFound)
	}
}

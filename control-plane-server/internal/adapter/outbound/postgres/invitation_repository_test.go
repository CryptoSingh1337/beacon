package postgres

import (
	"context"
	"errors"
	"fmt"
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
	want := domain.PendingInvitation{Id: bob.Id, ProjectId: checkout.Id, Project: "Checkout", Email: "bob@example.com", RoleId: editor.Id, Role: domain.EditorRole, InvitedBy: "Alice", InvitedByEmail: "alice@example.com"}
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

	if err := invitations.DeleteByProjects(ctx, []uint64{search.Id}, user.Id); err != nil {
		t.Fatalf("DeleteByProject: %v", err)
	}
	if pending, _ := items(invitations.FindPendingByProject(ctx, search.Id, firstPage)); len(pending) != 0 {
		t.Fatalf("FindPendingByProject after DeleteByProject = %+v, want none", pending)
	}
	if _, err := invitations.FindPendingByTokenHash(ctx, "hash-bob-search"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindPendingByTokenHash after DeleteByProject err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestInvitationRepository_CountSent(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	dave := createUser(t, pool, "dave@example.com")
	editor := builtInRole(t, pool, domain.EditorRole)
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	invitations := NewInvitationRepository(pool)
	organizationInvitations := NewOrganizationInvitationRepository(pool)
	now := time.Now().UTC()
	since := now.Add(-24 * time.Hour)
	tokens := 0
	invite := func(projectId uint64, email string, by uint64, at time.Time) domain.PendingInvitation {
		t.Helper()
		tokens++
		invitation, err := invitations.Create(ctx, domain.Invitation{ProjectId: projectId, Email: email, RoleId: editor.Id, TokenHash: fmt.Sprintf("project-%d", tokens), ExpiresAt: at.Add(time.Hour), CreatedBy: by, CreatedAt: at})
		if err != nil {
			t.Fatalf("Create invitation: %v", err)
		}
		return invitation
	}
	inviteToOrganization := func(organizationId uint64, email string, by uint64, at time.Time) {
		t.Helper()
		tokens++
		invitation := domain.OrganizationInvitation{OrganizationId: organizationId, Email: email, Role: domain.MEMBER, TokenHash: fmt.Sprintf("organization-%d", tokens), ExpiresAt: at.Add(time.Hour), CreatedBy: by, CreatedAt: at}
		if _, err := organizationInvitations.Create(ctx, invitation); err != nil {
			t.Fatalf("Create organization invitation: %v", err)
		}
	}

	accepted := invite(checkout.Id, "bob@example.com", alice.Id, now.Add(-time.Hour))
	if _, err := invitations.Accept(ctx, accepted.Id, alice.Id, now); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	revoked := invite(search.Id, "BOB@example.com", alice.Id, now.Add(-time.Hour))
	if _, err := invitations.Delete(ctx, search.Id, revoked.Id, alice.Id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	invite(checkout.Id, "carol@example.com", alice.Id, now.Add(-25*time.Hour))
	inviteToOrganization(checkout.OrganizationId, "bob@example.com", alice.Id, now.Add(-time.Minute))
	inviteToOrganization(search.OrganizationId, "Bob@Example.com", dave.Id, now.Add(-time.Minute))

	sentBy := []struct {
		userId       uint64
		since        time.Time
		project      int
		organization int
	}{
		{alice.Id, since, 2, 1},
		{alice.Id, now.Add(-26 * time.Hour), 3, 1},
		{dave.Id, since, 0, 1},
		{999, since, 0, 0},
	}
	for _, tt := range sentBy {
		project, err := invitations.CountSentBy(ctx, tt.userId, tt.since)
		if err != nil || project != tt.project {
			t.Fatalf("CountSentBy(%d, %v) = %d, %v, want %d", tt.userId, tt.since, project, err, tt.project)
		}
		organization, err := organizationInvitations.CountSentBy(ctx, tt.userId, tt.since)
		if err != nil || organization != tt.organization {
			t.Fatalf("organization CountSentBy(%d, %v) = %d, %v, want %d", tt.userId, tt.since, organization, err, tt.organization)
		}
	}
	sentTo := []struct {
		email        string
		since        time.Time
		project      int
		organization int
	}{
		{"BOB@EXAMPLE.COM", since, 2, 2},
		{"carol@example.com", since, 0, 0},
		{"carol@example.com", now.Add(-26 * time.Hour), 1, 0},
		{"nobody@example.com", since, 0, 0},
	}
	for _, tt := range sentTo {
		project, err := invitations.CountSentTo(ctx, tt.email, tt.since)
		if err != nil || project != tt.project {
			t.Fatalf("CountSentTo(%q, %v) = %d, %v, want %d", tt.email, tt.since, project, err, tt.project)
		}
		organization, err := organizationInvitations.CountSentTo(ctx, tt.email, tt.since)
		if err != nil || organization != tt.organization {
			t.Fatalf("organization CountSentTo(%q, %v) = %d, %v, want %d", tt.email, tt.since, organization, err, tt.organization)
		}
	}
}

package postgres

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestAuditEventRepository(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	bobUser := newUser("bob@example.com")
	bobUser.Name, bobUser.Image = "Bob", "https://example.com/bob.png"
	bob, err := NewUserRepository(pool).Create(ctx, bobUser)
	if err != nil {
		t.Fatalf("Create bob: %v", err)
	}
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	production := newEnvironment(t, pool, alice.Id, checkout.Id, "production")
	apiKey, err := NewApiKeyRepository(pool).Create(ctx, domain.ApiKey{Name: "checkout-service", KeyHash: "hashcs01", KeyPrefix: "bcn_hash", ProjectId: checkout.Id, CreatedBy: bob.Id, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Create API key: %v", err)
	}
	audit := NewAuditEventRepository(pool)

	events := []domain.AuditEvent{
		{ProjectId: &checkout.Id, Type: domain.AuditRoleCreated, TargetId: 20, TargetName: "Release manager", CreatedBy: alice.Id},
		{ProjectId: &search.Id, Type: domain.AuditRoleCreated, TargetId: 21, TargetName: "Auditor", CreatedBy: alice.Id},
		{ProjectId: &checkout.Id, EnvironmentId: &production.Id, Type: domain.AuditFlagEnabled, TargetId: 7, TargetName: "new-checkout", ApiKeyId: &apiKey.Id, Mcp: &domain.AuditMcp{Id: apiKey.Id, Name: "checkout-service"}, CreatedBy: bob.Id},
	}
	start := time.Now()
	if err := audit.Create(ctx, events); err != nil {
		t.Fatalf("Create three events in one insert: %v", err)
	}
	if err := audit.Create(ctx, nil); err != nil {
		t.Fatalf("Create of no events: %v", err)
	}

	page, err := audit.FindByProject(ctx, checkout.Id, firstPage)
	if err != nil {
		t.Fatalf("FindByProject: %v", err)
	}
	if len(page.Items) != 2 || page.NextCursor != nil {
		t.Fatalf("page = %+v, want checkout's two events and no next cursor", page)
	}
	enabled, created := page.Items[0], page.Items[1]
	wantEnabled := domain.AuditEventWithActor{
		Id:          3,
		Type:        domain.AuditFlagEnabled,
		TargetId:    7,
		TargetName:  "new-checkout",
		Actor:       domain.AuditActor{UserId: bob.Id, Name: "Bob", Email: "bob@example.com", Image: "https://example.com/bob.png"},
		ApiKey:      &domain.AuditApiKey{Id: apiKey.Id, Name: "checkout-service"},
		Mcp:         &domain.AuditMcp{Id: apiKey.Id, Name: "checkout-service"},
		Environment: &domain.AuditEnvironment{Id: production.Id, Key: "production", Name: "production"},
		CreatedAt:   enabled.CreatedAt,
	}
	if !reflect.DeepEqual(enabled, wantEnabled) {
		t.Fatalf("newest = %+v, want %+v", enabled, wantEnabled)
	}
	if enabled.CreatedAt.Before(start.Add(-time.Minute)) || enabled.CreatedAt.After(time.Now().Add(time.Minute)) {
		t.Fatalf("created_at = %v, want about now", enabled.CreatedAt)
	}
	if created.Id != 1 || created.Type != domain.AuditRoleCreated || created.TargetName != "Release manager" || created.Actor.UserId != alice.Id || created.ApiKey != nil || created.Mcp != nil || created.Environment != nil {
		t.Fatalf("oldest = %+v, want alice's role.created, not through MCP, with no environment", created)
	}

	if _, err := NewProjectRepository(pool).Delete(ctx, []uint64{checkout.Id}, alice.Id); err != nil {
		t.Fatalf("Delete project: %v", err)
	}
	if _, err := NewEnvironmentRepository(pool).Delete(ctx, checkout.Id, production.Id, alice.Id); err != nil {
		t.Fatalf("Delete environment: %v", err)
	}
	page, err = audit.FindByProject(ctx, checkout.Id, firstPage)
	if err != nil || len(page.Items) != 2 || page.Items[0].Environment == nil || page.Items[0].Environment.Key != "production" {
		t.Fatalf("after deletes = %+v, %v, want both events kept with the deleted environment", page, err)
	}
}

func TestAuditEventRepository_FindByOrganization(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	alice := createUser(t, pool, "alice@example.com")
	checkout := newProject(t, pool, alice.Id, "Checkout")
	search := newProject(t, pool, alice.Id, "Search")
	audit := NewAuditEventRepository(pool)

	events := []domain.AuditEvent{
		{OrganizationId: &checkout.OrganizationId, Type: domain.AuditOrganizationUpdated, TargetId: checkout.OrganizationId, TargetName: "Acme", CreatedBy: alice.Id},
		{OrganizationId: &checkout.OrganizationId, ProjectId: &checkout.Id, Type: domain.AuditProjectCreated, TargetId: checkout.Id, TargetName: "Checkout", Mcp: &domain.AuditMcp{Id: 4, Name: "Claude"}, CreatedBy: alice.Id},
		{ProjectId: &checkout.Id, Type: domain.AuditRoleCreated, TargetId: 20, TargetName: "Release manager", CreatedBy: alice.Id},
		{OrganizationId: &search.OrganizationId, Type: domain.AuditOrganizationUpdated, TargetId: search.OrganizationId, TargetName: "Globex", CreatedBy: alice.Id},
	}
	for _, event := range events {
		if err := audit.Create(ctx, []domain.AuditEvent{event}); err != nil {
			t.Fatalf("Create %s: %v", event.Type, err)
		}
	}

	page, err := audit.FindByOrganization(ctx, checkout.OrganizationId, firstPage)
	if err != nil {
		t.Fatalf("FindByOrganization: %v", err)
	}
	var types []domain.AuditEventType
	for _, event := range page.Items {
		types = append(types, event.Type)
	}
	if want := []domain.AuditEventType{domain.AuditProjectCreated, domain.AuditOrganizationUpdated}; !reflect.DeepEqual(types, want) || page.NextCursor != nil {
		t.Fatalf("types = %v, next = %v, want %v and no next cursor", types, page.NextCursor, want)
	}
	if created := page.Items[0]; created.TargetId != checkout.Id || created.TargetName != "Checkout" || created.Actor.UserId != alice.Id || !reflect.DeepEqual(created.Mcp, &domain.AuditMcp{Id: 4, Name: "Claude"}) || created.Environment != nil {
		t.Fatalf("project.created = %+v, want checkout created by alice through MCP with no environment", created)
	}
	if updated := page.Items[1]; updated.Mcp != nil {
		t.Fatalf("organization.updated = %+v, want it not through MCP", updated)
	}

	page, err = audit.FindByProject(ctx, checkout.Id, firstPage)
	if err != nil {
		t.Fatalf("FindByProject: %v", err)
	}
	types = nil
	for _, event := range page.Items {
		types = append(types, event.Type)
	}
	if want := []domain.AuditEventType{domain.AuditRoleCreated, domain.AuditProjectCreated}; !reflect.DeepEqual(types, want) {
		t.Fatalf("project types = %v, want %v", types, want)
	}
}

package service

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeAuditEvents struct {
	events  []domain.AuditEvent
	creates int
}

func (f *fakeAuditEvents) Create(_ context.Context, events []domain.AuditEvent) error {
	f.creates++
	f.events = append(f.events, events...)
	return nil
}

func (f *fakeAuditEvents) FindByProject(_ context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
	items := []domain.AuditEventWithActor{}
	for _, event := range slices.Backward(f.events) {
		if event.ProjectId != nil && *event.ProjectId == projectId {
			items = append(items, domain.AuditEventWithActor{Type: event.Type, TargetId: event.TargetId, TargetName: event.TargetName})
		}
	}
	return domain.Page[domain.AuditEventWithActor]{Items: items}, nil
}

func (f *fakeAuditEvents) FindByOrganization(_ context.Context, organizationId uint64, _ domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error) {
	items := []domain.AuditEventWithActor{}
	for _, event := range slices.Backward(f.events) {
		if event.OrganizationId != nil && *event.OrganizationId == organizationId {
			items = append(items, domain.AuditEventWithActor{Type: event.Type, TargetId: event.TargetId, TargetName: event.TargetName})
		}
	}
	return domain.Page[domain.AuditEventWithActor]{Items: items}, nil
}

func TestRecordProjectEvent(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)

	if err := svc.RecordProjectEvent(context.Background(), 5, domain.AuditRoleCreated, 20, "Release manager", 3); err != nil {
		t.Fatalf("RecordProjectEvent: %v", err)
	}
	want := []domain.AuditEvent{{ProjectId: new(uint64(5)), Type: domain.AuditRoleCreated, TargetId: 20, TargetName: "Release manager", CreatedBy: 3}}
	if !reflect.DeepEqual(audit.events, want) {
		t.Fatalf("events = %+v, want %+v", audit.events, want)
	}
}

func TestRecordFlagEvent(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	flag := domain.Flag{Id: 9, EnvironmentId: 4, Key: "new-checkout", Name: "New checkout"}

	if err := svc.RecordFlagEvent(context.Background(), 5, domain.AuditFlagEnabled, flag, 3); err != nil {
		t.Fatalf("RecordFlagEvent: %v", err)
	}
	want := []domain.AuditEvent{{ProjectId: new(uint64(5)), EnvironmentId: new(uint64(4)), Type: domain.AuditFlagEnabled, TargetId: 9, TargetName: "new-checkout", CreatedBy: 3}}
	if !reflect.DeepEqual(audit.events, want) {
		t.Fatalf("events = %+v, want %+v", audit.events, want)
	}
}

func TestRecordEvents_ManyInOneInsert(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	ctx := domain.WithApiKeyId(context.Background(), 12)
	flags := []domain.Flag{{Id: 9, EnvironmentId: 4, Key: "checkout"}, {Id: 10, EnvironmentId: 4, Key: "tips"}}
	attributes := []domain.ContextAttribute{{Id: 2, Path: "Rider.city"}, {Id: 3, Path: "Rider.age"}}
	projects := []domain.Project{{Id: 5, OrganizationId: 4, Name: "Checkout"}, {Id: 6, OrganizationId: 4, Name: "Search"}}

	if err := svc.RecordFlagEvents(ctx, 5, domain.AuditFlagPromoted, flags, 3); err != nil {
		t.Fatalf("RecordFlagEvents: %v", err)
	}
	if err := svc.RecordAttributeEvents(ctx, 5, domain.AuditAttributeCreated, attributes, 3); err != nil {
		t.Fatalf("RecordAttributeEvents: %v", err)
	}
	if err := svc.RecordProjectLifecycleEvents(ctx, domain.AuditProjectDeleted, projects, 3); err != nil {
		t.Fatalf("RecordProjectLifecycleEvents: %v", err)
	}
	if audit.creates != 3 || len(audit.events) != 6 {
		t.Fatalf("%d inserts of %d events, want 3 inserts of 6", audit.creates, len(audit.events))
	}
	var names []string
	for _, event := range audit.events {
		if event.ApiKeyId == nil || *event.ApiKeyId != 12 || event.CreatedBy != 3 {
			t.Fatalf("event = %+v, want key 12 and user 3 on every event", event)
		}
		names = append(names, event.TargetName)
	}
	if want := []string{"checkout", "tips", "Rider.city", "Rider.age", "Checkout", "Search"}; !slices.Equal(names, want) {
		t.Fatalf("targets = %v, want %v in order", names, want)
	}
	if *audit.events[1].EnvironmentId != 4 || *audit.events[3].ProjectId != 5 || *audit.events[5].OrganizationId != 4 || *audit.events[5].ProjectId != 6 {
		t.Fatalf("events = %+v, want each kind's scope ids", audit.events)
	}
}

func TestRecordEvents_WithAnApiKey(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	ctx := domain.WithApiKeyId(context.Background(), 12)
	project := domain.Project{Id: 5, OrganizationId: 4, Name: "Checkout"}

	if err := svc.RecordProjectEvent(ctx, 5, domain.AuditRoleCreated, 20, "Release manager", 3); err != nil {
		t.Fatalf("RecordProjectEvent: %v", err)
	}
	if err := svc.RecordFlagEvent(ctx, 5, domain.AuditFlagEnabled, domain.Flag{Id: 9, EnvironmentId: 4, Key: "new-checkout"}, 3); err != nil {
		t.Fatalf("RecordFlagEvent: %v", err)
	}
	if err := svc.RecordProjectLifecycleEvent(ctx, domain.AuditProjectDeleted, project, 3); err != nil {
		t.Fatalf("RecordProjectLifecycleEvent: %v", err)
	}
	if err := svc.RecordOrganizationEvent(ctx, 4, domain.AuditOrganizationUpdated, 4, "Acme", 3); err != nil {
		t.Fatalf("RecordOrganizationEvent: %v", err)
	}
	for _, event := range audit.events {
		if event.ApiKeyId == nil || *event.ApiKeyId != 12 || event.CreatedBy != 3 {
			t.Fatalf("event = %+v, want API key 12 and its creator, user 3", event)
		}
	}
}

func TestRecordEvents_ThroughMcp(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	ctx := domain.WithMcp(context.Background(), domain.AuditMcp{Id: 4, Name: "Claude"})
	project := domain.Project{Id: 5, OrganizationId: 4, Name: "Checkout"}

	if err := svc.RecordProjectEvent(ctx, 5, domain.AuditRoleCreated, 20, "Release manager", 3); err != nil {
		t.Fatalf("RecordProjectEvent: %v", err)
	}
	if err := svc.RecordFlagEvent(ctx, 5, domain.AuditFlagEnabled, domain.Flag{Id: 9, EnvironmentId: 4, Key: "new-checkout"}, 3); err != nil {
		t.Fatalf("RecordFlagEvent: %v", err)
	}
	if err := svc.RecordProjectLifecycleEvent(ctx, domain.AuditProjectDeleted, project, 3); err != nil {
		t.Fatalf("RecordProjectLifecycleEvent: %v", err)
	}
	if err := svc.RecordOrganizationEvent(ctx, 4, domain.AuditOrganizationUpdated, 4, "Acme", 3); err != nil {
		t.Fatalf("RecordOrganizationEvent: %v", err)
	}
	if len(audit.events) != 4 {
		t.Fatalf("events = %+v, want four", audit.events)
	}
	for _, event := range audit.events {
		if !reflect.DeepEqual(event.Mcp, &domain.AuditMcp{Id: 4, Name: "Claude"}) {
			t.Fatalf("mcp = %+v, want grant 4, Claude", event.Mcp)
		}
	}
}

func TestListProjectAuditEvents(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	ctx := context.Background()
	for _, record := range []struct {
		projectId uint64
		eventType domain.AuditEventType
	}{{5, domain.AuditRoleCreated}, {6, domain.AuditRoleCreated}, {5, domain.AuditRoleDeleted}} {
		if err := svc.RecordProjectEvent(ctx, record.projectId, record.eventType, 20, "Release manager", 1); err != nil {
			t.Fatalf("RecordProjectEvent: %v", err)
		}
	}

	page, err := svc.ListProjectEvents(ctx, domain.ListProjectAuditEventsQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	var types []domain.AuditEventType
	for _, event := range page.Items {
		types = append(types, event.Type)
	}
	if want := []domain.AuditEventType{domain.AuditRoleDeleted, domain.AuditRoleCreated}; !slices.Equal(types, want) {
		t.Fatalf("types = %v, want %v", types, want)
	}
}

func TestRecordOrganizationEvent(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)

	if err := svc.RecordOrganizationEvent(context.Background(), 4, domain.AuditOrganizationUpdated, 4, "Acme", 3); err != nil {
		t.Fatalf("RecordOrganizationEvent: %v", err)
	}
	want := []domain.AuditEvent{{OrganizationId: new(uint64(4)), Type: domain.AuditOrganizationUpdated, TargetId: 4, TargetName: "Acme", CreatedBy: 3}}
	if !reflect.DeepEqual(audit.events, want) {
		t.Fatalf("events = %+v, want %+v", audit.events, want)
	}
}

func TestRecordProjectLifecycleEvent(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	project := domain.Project{Id: 5, OrganizationId: 4, Key: "checkout", Name: "Checkout"}

	if err := svc.RecordProjectLifecycleEvent(context.Background(), domain.AuditProjectCreated, project, 3); err != nil {
		t.Fatalf("RecordProjectLifecycleEvent: %v", err)
	}
	want := []domain.AuditEvent{{OrganizationId: new(uint64(4)), ProjectId: new(uint64(5)), Type: domain.AuditProjectCreated, TargetId: 5, TargetName: "Checkout", CreatedBy: 3}}
	if !reflect.DeepEqual(audit.events, want) {
		t.Fatalf("events = %+v, want %+v", audit.events, want)
	}
}

func TestListOrganizationAuditEvents(t *testing.T) {
	audit := &fakeAuditEvents{}
	svc := NewAuditDomainService(audit)
	ctx := context.Background()
	if err := svc.RecordOrganizationEvent(ctx, 4, domain.AuditOrganizationUpdated, 4, "Acme", 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordOrganizationEvent(ctx, 6, domain.AuditOrganizationUpdated, 6, "Globex", 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordProjectEvent(ctx, 5, domain.AuditProjectUpdated, 5, "Checkout", 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordProjectLifecycleEvent(ctx, domain.AuditProjectCreated, domain.Project{Id: 5, OrganizationId: 4, Name: "Checkout"}, 1); err != nil {
		t.Fatal(err)
	}

	page, err := svc.ListOrganizationEvents(ctx, domain.ListOrganizationAuditEventsQuery{OrganizationId: 4, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	var types []domain.AuditEventType
	for _, event := range page.Items {
		types = append(types, event.Type)
	}
	if want := []domain.AuditEventType{domain.AuditProjectCreated, domain.AuditOrganizationUpdated}; !slices.Equal(types, want) {
		t.Fatalf("types = %v, want %v", types, want)
	}
}

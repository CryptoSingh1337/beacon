package service

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeAuditEvents struct {
	events []domain.AuditEvent
}

func (f *fakeAuditEvents) Create(_ context.Context, event domain.AuditEvent) error {
	f.events = append(f.events, event)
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

package handlers

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAudit struct {
	err    error
	called bool
	events []domain.AuditEventWithActor
	next   *uint64
	list   domain.ListProjectAuditEventsQuery
	org    domain.ListOrganizationAuditEventsQuery
}

func (s *stubAudit) ListProjectAuditEvents(_ context.Context, query domain.ListProjectAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error) {
	s.called, s.list = true, query
	if s.events == nil {
		s.events = []domain.AuditEventWithActor{}
	}
	return domain.Page[domain.AuditEventWithActor]{Items: s.events, NextCursor: s.next}, s.err
}

func (s *stubAudit) ListOrganizationAuditEvents(_ context.Context, query domain.ListOrganizationAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error) {
	s.called, s.org = true, query
	if s.events == nil {
		s.events = []domain.AuditEventWithActor{}
	}
	return domain.Page[domain.AuditEventWithActor]{Items: s.events, NextCursor: s.next}, s.err
}

func serveAudit[T any](t *testing.T, audit *stubAudit, method string, path string) (int, string, result[T]) {
	t.Helper()
	h := NewAuditHandler(audit)
	e := echo.New()
	e.GET("/projects/:projectKey/audit-log", h.ListProject, signedIn, inProject)
	e.GET("/organizations/:orgKey/audit-log", h.ListOrganization, signedIn, inOrganization)
	return serve[T](t, e, jsonRequest(method, path, ""))
}

func TestListProjectAuditEvents(t *testing.T) {
	audit := &stubAudit{next: new(uint64(40)), events: []domain.AuditEventWithActor{
		{
			Id:          41,
			Type:        domain.AuditFlagEnabled,
			TargetId:    7,
			TargetName:  "new-checkout",
			Actor:       domain.AuditActor{UserId: 3, Name: "Asha", Email: "asha@example.com", Image: "https://example.com/asha.png"},
			ApiKey:      &domain.AuditApiKey{Id: 12, Name: "checkout-service"},
			Mcp:         &domain.AuditMcp{Id: 12, Name: "checkout-service"},
			Environment: &domain.AuditEnvironment{Id: 2, Key: "production", Name: "Production"},
			CreatedAt:   time.Date(2026, 11, 4, 14, 2, 11, 0, time.UTC),
		},
		{
			Id:         40,
			Type:       domain.AuditMemberRolesChanged,
			TargetId:   9,
			TargetName: "Ravi",
			Actor:      domain.AuditActor{UserId: 1, Name: "Meera", Email: "meera@example.com", Image: "https://example.com/meera.png"},
			CreatedAt:  time.Date(2026, 11, 4, 9, 10, 0, 0, time.UTC),
		},
	}}

	status, _, res := serveAudit[page](t, audit, http.MethodGet, "/projects/checkout/audit-log")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if audit.list.ProjectId != 5 || audit.list.Page != (domain.PageRequest{Limit: domain.DefaultPageLimit}) {
		t.Fatalf("query = %+v, want project 5 and the default page", audit.list)
	}
	want := []map[string]any{
		{
			"id":          float64(41),
			"type":        "flag.enabled",
			"actor":       map[string]any{"user_id": float64(3), "name": "Asha", "email": "asha@example.com", "image": "https://example.com/asha.png"},
			"api_key":     map[string]any{"id": float64(12), "name": "checkout-service"},
			"mcp":         map[string]any{"id": float64(12), "name": "checkout-service"},
			"target":      map[string]any{"id": float64(7), "name": "new-checkout"},
			"environment": map[string]any{"id": float64(2), "key": "production", "name": "Production"},
			"created_at":  "2026-11-04T14:02:11Z",
		},
		{
			"id":          float64(40),
			"type":        "member.roles_changed",
			"actor":       map[string]any{"user_id": float64(1), "name": "Meera", "email": "meera@example.com", "image": "https://example.com/meera.png"},
			"api_key":     nil,
			"mcp":         nil,
			"target":      map[string]any{"id": float64(9), "name": "Ravi"},
			"environment": nil,
			"created_at":  "2026-11-04T09:10:00Z",
		},
	}
	if !reflect.DeepEqual(res.Data.Items, want) || res.Data.NextCursor == nil || *res.Data.NextCursor != 40 {
		t.Fatalf("data = %+v, want %+v with next cursor 40", res.Data, want)
	}
}

func TestListProjectAuditEvents_Empty(t *testing.T) {
	_, body, _ := serveAudit[page](t, &stubAudit{}, http.MethodGet, "/projects/checkout/audit-log")
	if body != `{"data":{"items":[],"next_cursor":null}}`+"\n" {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestListOrganizationAuditEvents(t *testing.T) {
	audit := &stubAudit{events: []domain.AuditEventWithActor{{
		Id:         12,
		Type:       domain.AuditOrganizationMemberRoleChanged,
		TargetId:   9,
		TargetName: "Ravi",
		Actor:      domain.AuditActor{UserId: 1, Name: "Meera", Email: "meera@example.com", Image: "https://example.com/meera.png"},
		CreatedAt:  time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC),
	}}}

	status, _, res := serveAudit[page](t, audit, http.MethodGet, "/organizations/acme/audit-log")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if audit.org.OrganizationId != 4 || audit.org.Page != (domain.PageRequest{Limit: domain.DefaultPageLimit}) {
		t.Fatalf("query = %+v, want organization 4 and the default page", audit.org)
	}
	want := []map[string]any{{
		"id":          float64(12),
		"type":        "organization_member.role_changed",
		"actor":       map[string]any{"user_id": float64(1), "name": "Meera", "email": "meera@example.com", "image": "https://example.com/meera.png"},
		"api_key":     nil,
		"mcp":         nil,
		"target":      map[string]any{"id": float64(9), "name": "Ravi"},
		"environment": nil,
		"created_at":  "2026-11-05T08:00:00Z",
	}}
	if !reflect.DeepEqual(res.Data.Items, want) || res.Data.NextCursor != nil {
		t.Fatalf("data = %+v, want %+v and no next cursor", res.Data, want)
	}
}

func TestListOrganizationAuditEvents_Empty(t *testing.T) {
	_, body, _ := serveAudit[page](t, &stubAudit{}, http.MethodGet, "/organizations/acme/audit-log")
	if body != `{"data":{"items":[],"next_cursor":null}}`+"\n" {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var releaseManager = domain.RoleWithPolicies{
	Id:          21,
	ProjectId:   new(uint64(5)),
	Name:        "Release manager",
	Description: new("Ships flags to production"),
	Policies:    []domain.PolicyRef{{Id: 2, Name: "Editor access"}, {Id: 12, Name: "Release"}},
	Version:     3,
	CreatedAt:   time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

type stubRoles struct {
	err    error
	called bool
	roles  []domain.RoleWithPolicies
	list   domain.ListRolesQuery
	create domain.CreateRoleCommand
	update domain.UpdateRoleCommand
	delete domain.DeleteRoleCommand
}

func (s *stubRoles) ListRoles(_ context.Context, query domain.ListRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	s.called, s.list = true, query
	return domain.Page[domain.RoleWithPolicies]{Items: s.roles}, s.err
}

func (s *stubRoles) CreateRole(_ context.Context, command domain.CreateRoleCommand) (domain.RoleWithPolicies, error) {
	s.called, s.create = true, command
	return releaseManager, s.err
}

func (s *stubRoles) UpdateRole(_ context.Context, command domain.UpdateRoleCommand) (domain.RoleWithPolicies, error) {
	s.called, s.update = true, command
	return releaseManager, s.err
}

func (s *stubRoles) DeleteRole(_ context.Context, command domain.DeleteRoleCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func serveRoles[T any](t *testing.T, roles *stubRoles, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewRoleHandler(roles)
	e := echo.New()
	e.GET("/projects/:projectKey/roles", h.List, signedIn, inProject)
	e.POST("/projects/:projectKey/roles", h.Create, signedIn, inProject)
	e.PUT("/projects/:projectKey/roles/:roleId", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey/roles/:roleId", h.Delete, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkReleaseManager(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":          float64(21),
		"project_id":  float64(5),
		"name":        "Release manager",
		"description": "Ships flags to production",
		"policies": []any{
			map[string]any{"id": float64(2), "name": "Editor access"},
			map[string]any{"id": float64(12), "name": "Release"},
		},
		"version":    float64(3),
		"created_at": "2026-10-20T00:00:00Z",
		"updated_at": nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListRoles(t *testing.T) {
	owner := domain.RoleWithPolicies{Id: 1, Name: domain.OwnerRole, Policies: []domain.PolicyRef{}}
	roles := &stubRoles{roles: []domain.RoleWithPolicies{owner, releaseManager}}
	status, _, res := serveRoles[page](t, roles, http.MethodGet, "/projects/checkout/roles", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if roles.list != (domain.ListRolesQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", roles.list)
	}
	if len(res.Data.Items) != 2 {
		t.Fatalf("data = %v, want two roles", res.Data)
	}
	if res.Data.Items[0]["name"] != domain.OwnerRole || res.Data.Items[0]["project_id"] != nil || !reflect.DeepEqual(res.Data.Items[0]["policies"], []any{}) {
		t.Fatalf("built-in role = %v, want OWNER with no project and no policies", res.Data.Items[0])
	}
	checkReleaseManager(t, res.Data.Items[1])

	_, body, _ := serveRoles[any](t, &stubRoles{}, http.MethodGet, "/projects/checkout/roles", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestCreateRole(t *testing.T) {
	roles := &stubRoles{}
	body := `{"name": "Release manager", "description": "Ships flags to production", "policy_ids": [2, 12]}`
	status, _, res := serveRoles[map[string]any](t, roles, http.MethodPost, "/projects/checkout/roles", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreateRoleCommand{UserId: 1, ProjectId: 5, Name: "Release manager", Description: new("Ships flags to production"), PolicyIds: []uint64{2, 12}}
	if !reflect.DeepEqual(roles.create, want) {
		t.Fatalf("command = %+v, want %+v", roles.create, want)
	}
	checkReleaseManager(t, res.Data)
}

func TestUpdateRole(t *testing.T) {
	roles := &stubRoles{}
	status, _, res := serveRoles[map[string]any](t, roles, http.MethodPut, "/projects/checkout/roles/21", `{"version": 2, "name": "Release manager", "policy_ids": [12]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdateRoleCommand{UserId: 1, ProjectId: 5, RoleId: 21, Version: 2, Name: "Release manager", PolicyIds: []uint64{12}}
	if !reflect.DeepEqual(roles.update, want) {
		t.Fatalf("command = %+v, want %+v", roles.update, want)
	}
	checkReleaseManager(t, res.Data)

	roles = &stubRoles{}
	status, _, _ = serveRoles[any](t, roles, http.MethodPut, "/projects/checkout/roles/21", `{"version": 2, "name": "Release manager"}`)
	if status != http.StatusOK || len(roles.update.PolicyIds) != 0 {
		t.Fatalf("status = %d, policy ids = %v, want 200 with no policies", status, roles.update.PolicyIds)
	}
}

func TestDeleteRole(t *testing.T) {
	roles := &stubRoles{}
	status, _, res := serveRoles[any](t, roles, http.MethodDelete, "/projects/checkout/roles/21", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if roles.delete != (domain.DeleteRoleCommand{UserId: 1, ProjectId: 5, RoleId: 21}) {
		t.Fatalf("command = %+v", roles.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestRoles_Error(t *testing.T) {
	builtIn := fmt.Errorf("%w: built-in roles are read-only", domain.ErrForbidden)
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"list unexpected error", http.MethodGet, "/projects/checkout/roles", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"create malformed json", http.MethodPost, "/projects/checkout/roles", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/projects/checkout/roles", `{"policy_ids": [2]}`, nil, http.StatusBadRequest, "name is required", false},
		{"create policy id over BIGINT", http.MethodPost, "/projects/checkout/roles", `{"name": "Ops", "policy_ids": [9223372036854775808]}`, nil, http.StatusBadRequest, "invalid policy_ids", false},
		{"create unknown policy", http.MethodPost, "/projects/checkout/roles", `{"name": "Ops", "policy_ids": [99]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"create name taken", http.MethodPost, "/projects/checkout/roles", `{"name": "editor"}`, domain.ErrRoleNameTaken, http.StatusConflict, domain.ErrRoleNameTaken.Error(), true},
		{"update invalid role id", http.MethodPut, "/projects/checkout/roles/abc", `{"name": "Ops"}`, nil, http.StatusBadRequest, "invalid roleId", false},
		{"update missing name", http.MethodPut, "/projects/checkout/roles/21", `{"version": 2}`, nil, http.StatusBadRequest, "version and name are required", false},
		{"update missing version", http.MethodPut, "/projects/checkout/roles/21", `{"name": "Ops"}`, nil, http.StatusBadRequest, "version and name are required", false},
		{"update policy id over BIGINT", http.MethodPut, "/projects/checkout/roles/21", `{"version": 2, "name": "Ops", "policy_ids": [9223372036854775808]}`, nil, http.StatusBadRequest, "invalid policy_ids", false},
		{"update built-in", http.MethodPut, "/projects/checkout/roles/1", `{"version": 1, "name": "Ops"}`, builtIn, http.StatusForbidden, builtIn.Error(), true},
		{"update another project's role", http.MethodPut, "/projects/checkout/roles/40", `{"version": 1, "name": "Ops"}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update stale version", http.MethodPut, "/projects/checkout/roles/21", `{"version": 1, "name": "Ops"}`, domain.ErrRoleChanged, http.StatusConflict, domain.ErrRoleChanged.Error(), true},
		{"delete invalid role id", http.MethodDelete, "/projects/checkout/roles/0", "", nil, http.StatusBadRequest, "invalid roleId", false},
		{"delete in use", http.MethodDelete, "/projects/checkout/roles/21", "", domain.ErrRoleInUse, http.StatusConflict, domain.ErrRoleInUse.Error(), true},
		{"delete built-in", http.MethodDelete, "/projects/checkout/roles/1", "", builtIn, http.StatusForbidden, builtIn.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			roles := &stubRoles{err: tt.err}
			status, _, res := serveRoles[any](t, roles, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if roles.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", roles.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
			if res.Data != nil {
				t.Fatalf("data = %v, want null", res.Data)
			}
		})
	}
}

package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAuthorization struct {
	err      error
	called   bool
	access   domain.Access
	accesses []domain.Access
	actions  []domain.Action
	query    domain.GetProjectAccessQuery
	list     domain.ListProjectAccessQuery
}

func (s *stubAuthorization) GetTarget(_ context.Context, _ domain.GetTargetQuery) (domain.Target, error) {
	return domain.Target{}, s.err
}

func (s *stubAuthorization) Authorize(_ context.Context, _ domain.AuthorizeQuery) error {
	return s.err
}

func (s *stubAuthorization) AuthorizeOrganization(_ context.Context, _ domain.AuthorizeOrganizationQuery) error {
	return s.err
}

func (s *stubAuthorization) ListProjectAccess(_ context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error) {
	s.called, s.list = true, query
	return s.accesses, s.err
}

func (s *stubAuthorization) GetProjectAccess(_ context.Context, query domain.GetProjectAccessQuery) (domain.Access, error) {
	s.called, s.query = true, query
	return s.access, s.err
}

func (s *stubAuthorization) ListActions(_ context.Context) ([]domain.Action, error) {
	s.called = true
	return s.actions, s.err
}

func serveAccess[T any](t *testing.T, authorization *stubAuthorization, path string) (int, string, result[T]) {
	t.Helper()
	h := NewAccessHandler(authorization)
	e := echo.New()
	e.GET("/projects/access", h.List, signedIn)
	e.GET("/projects/:projectKey/access", h.Get, signedIn, inProject)
	e.GET("/actions", h.ListActions, signedIn)
	return serve[T](t, e, jsonRequest(http.MethodGet, path, ""))
}

func TestListActions(t *testing.T) {
	authorization := &stubAuthorization{actions: []domain.Action{
		{Id: 1, Name: domain.ProjectRead, Description: "Read the project and its environments"},
		{Id: 15, Name: domain.FlagUpdate, Description: "Change a flag in an environment"},
		{Id: 9, Name: domain.MemberRemove, Description: "Remove members from the project"},
	}}
	status, _, res := serveAccess[[]ActionResponse](t, authorization, "/actions")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := []ActionResponse{
		{Id: 1, Name: domain.ProjectRead, Description: "Read the project and its environments", ResourceType: domain.PROJECT},
		{Id: 15, Name: domain.FlagUpdate, Description: "Change a flag in an environment", ResourceType: domain.ENVIRONMENT},
		{Id: 9, Name: domain.MemberRemove, Description: "Remove members from the project", ResourceType: domain.PROJECT},
	}
	if !slices.Equal(res.Data, want) {
		t.Fatalf("data = %+v, want %+v", res.Data, want)
	}

	_, body, _ := serveAccess[any](t, &stubAuthorization{}, "/actions")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestListProjectAccess(t *testing.T) {
	authorization := &stubAuthorization{accesses: []domain.Access{
		{ProjectId: 3, Owner: true, Roles: []string{domain.OwnerRole}, Documents: []domain.PolicyDocument{fullAccess}},
		{ProjectId: 7, Roles: []string{domain.ViewerRole}, Documents: []domain.PolicyDocument{viewerAccess}},
	}}
	status, _, res := serveAccess[[]map[string]any](t, authorization, "/projects/access")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if authorization.list != (domain.ListProjectAccessQuery{UserId: 1}) {
		t.Fatalf("query = %+v", authorization.list)
	}
	want := []map[string]any{
		{
			"project_id": float64(3),
			"owner":      true,
			"roles":      []any{domain.OwnerRole},
			"statements": []any{map[string]any{"effect": "ALLOW", "actions": []any{"*"}, "resources": []any{"*"}}},
		},
		{
			"project_id": float64(7),
			"owner":      false,
			"roles":      []any{domain.ViewerRole},
			"statements": []any{map[string]any{"effect": "ALLOW", "actions": []any{domain.ProjectRead, domain.EnvironmentRead}, "resources": []any{"project/*"}}},
		},
	}
	if !reflect.DeepEqual(res.Data, want) {
		t.Fatalf("data = %v, want %v", res.Data, want)
	}

	_, body, _ := serveAccess[any](t, &stubAuthorization{}, "/projects/access")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestGetProjectAccess(t *testing.T) {
	inline := domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
		{Effect: domain.DENY, Actions: []string{domain.FlagUpdate}, Resources: []string{"project/*/environment/production"}},
	}}
	authorization := &stubAuthorization{access: domain.Access{
		ProjectId: 5,
		Roles:     []string{domain.EditorRole, "Release managers"},
		Documents: []domain.PolicyDocument{editorAccess, inline},
	}}
	status, _, res := serveAccess[ProjectAccessResponse](t, authorization, "/projects/checkout/access")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if authorization.query != (domain.GetProjectAccessQuery{UserId: 1, ProjectId: 5}) {
		t.Fatalf("query = %+v", authorization.query)
	}
	want := ProjectAccessResponse{
		ProjectId: 5,
		Roles:     []string{domain.EditorRole, "Release managers"},
		Statements: []StatementBody{
			{Effect: domain.ALLOW, Actions: []string{domain.ProjectRead, domain.EnvironmentRead, domain.FlagUpdate}, Resources: []string{"project/*"}},
			{Effect: domain.DENY, Actions: []string{domain.FlagUpdate}, Resources: []string{"project/*/environment/production"}},
		},
	}
	if !reflect.DeepEqual(res.Data, want) {
		t.Fatalf("data = %+v, want %+v", res.Data, want)
	}

	_, body, _ := serveAccess[any](t, &stubAuthorization{access: domain.Access{ProjectId: 5}}, "/projects/checkout/access")
	if !strings.Contains(body, `"owner":false,"roles":[],"statements":[]`) {
		t.Fatalf("body = %s, want empty roles and statements arrays", body)
	}
}

func TestGetProjectAccess_Error(t *testing.T) {
	forbidden := fmt.Errorf("%w: %s", domain.ErrForbidden, domain.ProjectRead)
	tests := []struct {
		name       string
		path       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"list unexpected error", "/projects/access", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"actions unexpected error", "/actions", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"not a member", "/projects/checkout/access", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"forbidden", "/projects/checkout/access", forbidden, http.StatusForbidden, forbidden.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authorization := &stubAuthorization{err: tt.err}
			status, _, res := serveAccess[any](t, authorization, tt.path)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if authorization.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", authorization.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
		})
	}
}

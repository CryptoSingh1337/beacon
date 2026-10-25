package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAuthorization struct {
	err         error
	called      bool
	access      domain.ProjectAccess
	accesses    []domain.ProjectAccess
	permissions []domain.Permission
	query       domain.GetProjectAccessQuery
	list        domain.ListProjectAccessQuery
}

func (s *stubAuthorization) Authorize(_ context.Context, _ domain.AuthorizeQuery) error {
	return s.err
}

func (s *stubAuthorization) ListProjectAccess(_ context.Context, query domain.ListProjectAccessQuery) ([]domain.ProjectAccess, error) {
	s.called, s.list = true, query
	return s.accesses, s.err
}

func (s *stubAuthorization) GetProjectAccess(_ context.Context, query domain.GetProjectAccessQuery) (domain.ProjectAccess, error) {
	s.called, s.query = true, query
	return s.access, s.err
}

func (s *stubAuthorization) ListPermissions(_ context.Context) ([]domain.Permission, error) {
	s.called = true
	return s.permissions, s.err
}

func serveAccess[T any](t *testing.T, authorization *stubAuthorization, path string) (int, string, result[T]) {
	t.Helper()
	h := NewAccessHandler(authorization)
	e := echo.New()
	e.GET("/projects/access", h.List, signedIn)
	e.GET("/projects/:projectKey/access", h.Get, signedIn, inProject)
	e.GET("/permissions", h.ListPermissions, signedIn)
	return serve[T](t, e, jsonRequest(http.MethodGet, path, ""))
}

func TestListPermissions(t *testing.T) {
	authorization := &stubAuthorization{permissions: []domain.Permission{
		{Id: 1, Name: domain.ProjectRead, Description: "Read the project and its environments"},
		{Id: 5, Name: domain.EnvironmentUpdate, Description: "Rename an environment or change its description"},
		{Id: 8, Name: domain.MemberUpdate, Description: "Change members' roles and permission overrides"},
	}}
	status, _, res := serveAccess[[]PermissionResponse](t, authorization, "/permissions")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := []PermissionResponse{
		{Id: 1, Name: domain.ProjectRead, Description: "Read the project and its environments", SubjectType: domain.PROJECT},
		{Id: 5, Name: domain.EnvironmentUpdate, Description: "Rename an environment or change its description", SubjectType: domain.ENVIRONMENT},
		{Id: 8, Name: domain.MemberUpdate, Description: "Change members' roles and permission overrides", SubjectType: domain.PROJECT},
	}
	if !slices.Equal(res.Data, want) {
		t.Fatalf("data = %+v, want %+v", res.Data, want)
	}

	_, body, _ := serveAccess[any](t, &stubAuthorization{}, "/permissions")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestListProjectAccess(t *testing.T) {
	authorization := &stubAuthorization{accesses: []domain.ProjectAccess{
		{ProjectId: 3, Role: domain.OwnerRole, Permissions: []string{domain.ProjectDelete, domain.ProjectRead}},
		{ProjectId: 7, Role: domain.ViewerRole, Permissions: []string{domain.ProjectRead}},
	}}
	status, _, res := serveAccess[[]ProjectAccessResponse](t, authorization, "/projects/access")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if authorization.list != (domain.ListProjectAccessQuery{UserId: 1}) {
		t.Fatalf("query = %+v", authorization.list)
	}
	if len(res.Data) != 2 || res.Data[0].ProjectId != 3 || res.Data[0].Role != domain.OwnerRole || res.Data[1].ProjectId != 7 || res.Data[1].Permissions[0] != domain.ProjectRead {
		t.Fatalf("data = %+v", res.Data)
	}

	_, body, _ := serveAccess[any](t, &stubAuthorization{}, "/projects/access")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestGetProjectAccess(t *testing.T) {
	authorization := &stubAuthorization{access: domain.ProjectAccess{
		ProjectId:    5,
		Role:         domain.EditorRole,
		Permissions:  []string{domain.EnvironmentCreate, domain.ProjectRead},
		Environments: []domain.EnvironmentAccess{{EnvironmentId: 4, Role: domain.ViewerRole, Permissions: []string{}}},
	}}
	status, body, res := serveAccess[ProjectAccessResponse](t, authorization, "/projects/checkout/access")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if authorization.query != (domain.GetProjectAccessQuery{UserId: 1, ProjectId: 5}) {
		t.Fatalf("query = %+v", authorization.query)
	}
	if res.Data.ProjectId != 5 || res.Data.Role != domain.EditorRole || strings.Join(res.Data.Permissions, ",") != "environment:create,project:read" {
		t.Fatalf("data = %+v", res.Data)
	}
	if !strings.Contains(body, `"environments":[{"environment_id":4,"role":"VIEWER","permissions":[]}]`) {
		t.Fatalf("body = %s, want the environment's access", body)
	}

	empty := &stubAuthorization{access: domain.ProjectAccess{Role: domain.ViewerRole, Permissions: []string{}}}
	_, body, _ = serveAccess[any](t, empty, "/projects/checkout/access")
	if !strings.Contains(body, `"permissions":[],"environments":[]`) {
		t.Fatalf("body = %s, want empty permissions and environments arrays", body)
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

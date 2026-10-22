package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAuthorization struct {
	err    error
	called bool
	access domain.ProjectAccess
	query  domain.GetProjectAccessQuery
}

func (s *stubAuthorization) Authorize(_ context.Context, _ domain.AuthorizeQuery) error {
	return s.err
}

func (s *stubAuthorization) GetProjectAccess(_ context.Context, query domain.GetProjectAccessQuery) (domain.ProjectAccess, error) {
	s.called, s.query = true, query
	if s.err != nil {
		return domain.ProjectAccess{}, s.err
	}
	return s.access, nil
}

func serveAccess[T any](t *testing.T, authorization *stubAuthorization, path string) (int, string, result[T]) {
	t.Helper()
	h := NewAccessHandler(authorization)
	e := echo.New()
	e.GET("/projects/:projectId/access", h.Get, signedIn)
	return serve[T](t, e, jsonRequest(http.MethodGet, path, ""))
}

func TestGetProjectAccess(t *testing.T) {
	authorization := &stubAuthorization{access: domain.ProjectAccess{Role: domain.EditorRole, Permissions: []string{domain.EnvironmentCreate, domain.ProjectRead}}}
	status, _, res := serveAccess[ProjectAccessResponse](t, authorization, "/projects/5/access")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if authorization.query != (domain.GetProjectAccessQuery{UserId: 1, ProjectId: 5}) {
		t.Fatalf("query = %+v", authorization.query)
	}
	if res.Data.Role != domain.EditorRole || strings.Join(res.Data.Permissions, ",") != "environment:create,project:read" {
		t.Fatalf("data = %+v", res.Data)
	}

	empty := &stubAuthorization{access: domain.ProjectAccess{Role: domain.ViewerRole, Permissions: []string{}}}
	_, body, _ := serveAccess[any](t, empty, "/projects/5/access")
	if !strings.Contains(body, `"permissions":[]`) {
		t.Fatalf("body = %s, want an empty permissions array", body)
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
		{"invalid id", "/projects/abc/access", nil, http.StatusBadRequest, "invalid projectId", false},
		{"not a member", "/projects/5/access", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"forbidden", "/projects/5/access", forbidden, http.StatusForbidden, forbidden.Error(), true},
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

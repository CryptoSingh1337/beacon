package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAuthorization struct {
	err     error
	queries []domain.AuthorizeQuery
}

func (s *stubAuthorization) Authorize(_ context.Context, query domain.AuthorizeQuery) error {
	s.queries = append(s.queries, query)
	return s.err
}

func (s *stubAuthorization) ListProjectAccess(_ context.Context, _ domain.ListProjectAccessQuery) ([]domain.ProjectAccess, error) {
	return nil, s.err
}

func (s *stubAuthorization) GetProjectAccess(_ context.Context, _ domain.GetProjectAccessQuery) (domain.ProjectAccess, error) {
	return domain.ProjectAccess{}, s.err
}

func signedIn(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", domain.User{Id: 3})
		return next(c)
	}
}

func TestRequirePermission(t *testing.T) {
	ok := func(c *echo.Context) error { return c.NoContent(http.StatusOK) }
	tests := []struct {
		name   string
		path   string
		user   bool
		err    error
		status int
		want   []domain.AuthorizeQuery
	}{
		{"allowed", "/projects/5/environments/9", true, nil, http.StatusOK, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectId: 5, EnvironmentId: 9}}},
		{"allowed without an environment", "/projects/5", true, nil, http.StatusOK, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectId: 5}}},
		{"denied", "/projects/5", true, domain.ErrForbidden, http.StatusForbidden, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectId: 5}}},
		{"not a member", "/projects/5", true, domain.ErrNotFound, http.StatusNotFound, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectId: 5}}},
		{"invalid project id", "/projects/x", true, nil, http.StatusBadRequest, nil},
		{"invalid environment id", "/projects/5/environments/x", true, nil, http.StatusBadRequest, nil},
		{"not signed in", "/projects/5", false, nil, http.StatusUnauthorized, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authorization := &stubAuthorization{err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			if tt.user {
				e.Use(signedIn)
			}
			guard := RequirePermission(authorization, domain.EnvironmentUpdate)
			e.GET("/projects/:projectId", ok, guard)
			e.GET("/projects/:projectId/environments/:environmentId", ok, guard)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if !slices.Equal(authorization.queries, tt.want) {
				t.Fatalf("queries = %+v, want %+v", authorization.queries, tt.want)
			}
		})
	}
}

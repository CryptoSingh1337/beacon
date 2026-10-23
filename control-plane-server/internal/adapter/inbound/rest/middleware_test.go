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
	project domain.Project
	err     error
	queries []domain.AuthorizeQuery
}

func (s *stubAuthorization) Authorize(_ context.Context, query domain.AuthorizeQuery) (domain.Project, error) {
	s.queries = append(s.queries, query)
	return s.project, s.err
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
	ok := func(c *echo.Context) error {
		project, err := handlers.ContextProject(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, project.Key)
	}
	tests := []struct {
		name   string
		path   string
		user   bool
		err    error
		status int
		want   []domain.AuthorizeQuery
	}{
		{"allowed", "/projects/checkout/environments/9", true, nil, http.StatusOK, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectKey: "checkout", EnvironmentId: 9}}},
		{"allowed without an environment", "/projects/checkout", true, nil, http.StatusOK, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectKey: "checkout"}}},
		{"denied", "/projects/checkout", true, domain.ErrForbidden, http.StatusForbidden, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectKey: "checkout"}}},
		{"not a member or unknown key", "/projects/checkout", true, domain.ErrNotFound, http.StatusNotFound, []domain.AuthorizeQuery{{UserId: 3, Permission: domain.EnvironmentUpdate, ProjectKey: "checkout"}}},
		{"invalid environment id", "/projects/checkout/environments/x", true, nil, http.StatusBadRequest, nil},
		{"not signed in", "/projects/checkout", false, nil, http.StatusUnauthorized, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authorization := &stubAuthorization{project: domain.Project{Id: 5, Key: "checkout"}, err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			if tt.user {
				e.Use(signedIn)
			}
			guard := RequirePermission(authorization, domain.EnvironmentUpdate)
			e.GET("/projects/:projectKey", ok, guard)
			e.GET("/projects/:projectKey/environments/:environmentId", ok, guard)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusOK && rec.Body.String() != "checkout" {
				t.Fatalf("handler saw project %q, want checkout", rec.Body.String())
			}
			if !slices.Equal(authorization.queries, tt.want) {
				t.Fatalf("queries = %+v, want %+v", authorization.queries, tt.want)
			}
		})
	}
}

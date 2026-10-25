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

func (s *stubAuthorization) ListProjectAccess(_ context.Context, _ domain.ListProjectAccessQuery) ([]domain.Access, error) {
	return nil, s.err
}

func (s *stubAuthorization) GetProjectAccess(_ context.Context, _ domain.GetProjectAccessQuery) (domain.Access, error) {
	return domain.Access{}, s.err
}

func (s *stubAuthorization) ListActions(_ context.Context) ([]domain.Action, error) {
	return nil, s.err
}

type stubProjects struct {
	err  error
	keys []string
}

func (s *stubProjects) CreateProject(_ context.Context, _ domain.CreateProjectCommand) (domain.Project, error) {
	return domain.Project{}, s.err
}

func (s *stubProjects) ListProjects(_ context.Context, _ domain.ListProjectsQuery) ([]domain.Project, error) {
	return nil, s.err
}

func (s *stubProjects) GetProject(_ context.Context, query domain.GetProjectQuery) (domain.Project, error) {
	s.keys = append(s.keys, query.ProjectKey)
	return domain.Project{Id: 5, Key: query.ProjectKey}, s.err
}

func (s *stubProjects) UpdateProject(_ context.Context, _ domain.UpdateProjectCommand) (domain.Project, error) {
	return domain.Project{}, s.err
}

func (s *stubProjects) DeleteProject(_ context.Context, _ domain.DeleteProjectCommand) error {
	return s.err
}

type stubEnvironments struct{}

func (s *stubEnvironments) CreateEnvironment(_ context.Context, _ domain.CreateEnvironmentCommand) (domain.Environment, error) {
	return domain.Environment{}, nil
}

func (s *stubEnvironments) ListEnvironments(_ context.Context, _ domain.ListEnvironmentsQuery) ([]domain.Environment, error) {
	return nil, nil
}

func (s *stubEnvironments) GetEnvironment(_ context.Context, query domain.GetEnvironmentQuery) (domain.Environment, error) {
	if query != (domain.GetEnvironmentQuery{ProjectId: 5, EnvironmentId: 9}) {
		return domain.Environment{}, domain.ErrNotFound
	}
	return domain.Environment{Id: 9, ProjectId: 5, Key: "production"}, nil
}

func (s *stubEnvironments) UpdateEnvironment(_ context.Context, _ domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	return domain.Environment{}, nil
}

func (s *stubEnvironments) DeleteEnvironment(_ context.Context, _ domain.DeleteEnvironmentCommand) error {
	return nil
}

func signedIn(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", domain.User{Id: 3})
		return next(c)
	}
}

func TestNoStoreMiddleware(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(NoStoreMiddleware)
	e.GET("/ok", func(c *echo.Context) error { return c.JSON(http.StatusOK, handlers.Response{}) })
	for _, path := range []string{"/ok", "/missing"} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s Cache-Control = %q, want no-store", path, rec.Header().Get("Cache-Control"))
		}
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
	okInEnvironment := func(c *echo.Context) error {
		if _, err := handlers.ContextEnvironment(c); err != nil {
			return err
		}
		return ok(c)
	}
	tests := []struct {
		name       string
		path       string
		user       bool
		projectErr error
		err        error
		status     int
		keys       []string
		want       []domain.AuthorizeQuery
	}{
		{"allowed", "/projects/checkout/environments/9", true, nil, nil, http.StatusOK, []string{"checkout"}, []domain.AuthorizeQuery{{UserId: 3, ProjectId: 5, Action: domain.EnvironmentUpdate, Resource: "project/checkout/environment/production"}}},
		{"allowed without an environment", "/projects/checkout", true, nil, nil, http.StatusOK, []string{"checkout"}, []domain.AuthorizeQuery{{UserId: 3, ProjectId: 5, Action: domain.EnvironmentUpdate, Resource: "project/checkout"}}},
		{"unknown key", "/projects/missing", true, domain.ErrNotFound, nil, http.StatusNotFound, []string{"missing"}, nil},
		{"environment of another project", "/projects/checkout/environments/11", true, nil, nil, http.StatusNotFound, []string{"checkout"}, nil},
		{"denied", "/projects/checkout", true, nil, domain.ErrForbidden, http.StatusForbidden, []string{"checkout"}, []domain.AuthorizeQuery{{UserId: 3, ProjectId: 5, Action: domain.EnvironmentUpdate, Resource: "project/checkout"}}},
		{"denied in an environment", "/projects/checkout/environments/9", true, nil, domain.ErrForbidden, http.StatusForbidden, []string{"checkout"}, []domain.AuthorizeQuery{{UserId: 3, ProjectId: 5, Action: domain.EnvironmentUpdate, Resource: "project/checkout/environment/production"}}},
		{"not a member", "/projects/checkout", true, nil, domain.ErrNotFound, http.StatusNotFound, []string{"checkout"}, []domain.AuthorizeQuery{{UserId: 3, ProjectId: 5, Action: domain.EnvironmentUpdate, Resource: "project/checkout"}}},
		{"invalid environment id", "/projects/checkout/environments/x", true, nil, nil, http.StatusBadRequest, nil, nil},
		{"not signed in", "/projects/checkout", false, nil, nil, http.StatusUnauthorized, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &stubProjects{err: tt.projectErr}
			authorization := &stubAuthorization{err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			if tt.user {
				e.Use(signedIn)
			}
			guard := RequirePermission(projects, &stubEnvironments{}, authorization, domain.EnvironmentUpdate)
			e.GET("/projects/:projectKey", ok, guard)
			e.GET("/projects/:projectKey/environments/:environmentId", okInEnvironment, guard)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusOK && rec.Body.String() != "checkout" {
				t.Fatalf("handler saw project %q, want checkout", rec.Body.String())
			}
			if !slices.Equal(projects.keys, tt.keys) {
				t.Fatalf("looked up keys %v, want %v", projects.keys, tt.keys)
			}
			if !slices.Equal(authorization.queries, tt.want) {
				t.Fatalf("queries = %+v, want %+v", authorization.queries, tt.want)
			}
		})
	}
}

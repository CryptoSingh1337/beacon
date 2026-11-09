package handlers

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubEnvironments struct {
	err          error
	called       bool
	environments []domain.Environment
	create       domain.CreateEnvironmentCommand
	list         domain.ListEnvironmentsQuery
	update       domain.UpdateEnvironmentCommand
	protection   domain.SetEnvironmentProtectionCommand
	delete       domain.DeleteEnvironmentCommand
}

func (s *stubEnvironments) CreateEnvironment(_ context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error) {
	s.called, s.create = true, command
	return s.environment(9, command.ProjectId, command.Name)
}

func (s *stubEnvironments) ListEnvironments(_ context.Context, query domain.ListEnvironmentsQuery) (domain.Page[domain.Environment], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Environment]{Items: s.environments}, s.err
}

func (s *stubEnvironments) UpdateEnvironment(_ context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	s.called, s.update = true, command
	return s.environment(command.EnvironmentId, command.ProjectId, command.Name)
}

func (s *stubEnvironments) SetEnvironmentProtection(_ context.Context, command domain.SetEnvironmentProtectionCommand) (domain.Environment, error) {
	s.called, s.protection = true, command
	environment, err := s.environment(command.EnvironmentId, command.ProjectId, "Production")
	environment.Protected = command.Protected
	return environment, err
}

func (s *stubEnvironments) DeleteEnvironment(_ context.Context, command domain.DeleteEnvironmentCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubEnvironments) environment(id uint64, projectId uint64, name string) (domain.Environment, error) {
	if s.err != nil {
		return domain.Environment{}, s.err
	}
	key := strings.ToLower(name)
	return domain.Environment{Id: id, ProjectId: projectId, Key: key, Name: name, Version: 1, CreatedBy: 1, CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func serveEnvironments[T any](t *testing.T, environments *stubEnvironments, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewEnvironmentHandler(environments)
	e := echo.New()
	e.POST("/projects/:projectKey/environments", h.Create, signedIn, inProject)
	e.GET("/projects/:projectKey/environments", h.List, signedIn, inProject)
	e.PUT("/projects/:projectKey/environments/:environmentId", h.Update, signedIn, inProject, inEnvironment)
	e.DELETE("/projects/:projectKey/environments/:environmentId", h.Delete, signedIn, inProject, inEnvironment)
	e.PUT("/projects/:projectKey/environment-protection", h.SetProtection, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateEnvironment(t *testing.T) {
	environments := &stubEnvironments{}
	status, _, res := serveEnvironments[map[string]any](t, environments, http.MethodPost, "/projects/checkout/environments", `{"name": "Production"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreateEnvironmentCommand{UserId: 1, ProjectId: 5, Name: "Production"}
	if environments.create != want {
		t.Fatalf("command = %+v, want %+v", environments.create, want)
	}
	if res.Data["id"] != float64(9) || res.Data["project_id"] != float64(5) || res.Data["key"] != "production" || res.Data["version"] != float64(1) {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestListEnvironments(t *testing.T) {
	environments := &stubEnvironments{environments: []domain.Environment{{Id: 9, ProjectId: 5, Key: "production"}}}
	status, _, res := serveEnvironments[page](t, environments, http.MethodGet, "/projects/checkout/environments", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if environments.list != (domain.ListEnvironmentsQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) || len(res.Data.Items) != 1 || res.Data.Items[0]["key"] != "production" {
		t.Fatalf("query = %+v, data = %v", environments.list, res.Data)
	}

	_, body, _ := serveEnvironments[page](t, &stubEnvironments{}, http.MethodGet, "/projects/checkout/environments", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestUpdateEnvironment(t *testing.T) {
	environments := &stubEnvironments{}
	status, _, res := serveEnvironments[map[string]any](t, environments, http.MethodPut, "/projects/checkout/environments/4", `{"version": 3, "name": "Live", "description": "Customers"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	got := environments.update
	if got.UserId != 1 || got.ProjectId != 5 || got.EnvironmentId != 4 || got.Version != 3 || got.Name != "Live" || *got.Description != "Customers" {
		t.Fatalf("command = %+v", got)
	}
}

func TestDeleteEnvironment(t *testing.T) {
	environments := &stubEnvironments{}
	status, _, res := serveEnvironments[map[string]any](t, environments, http.MethodDelete, "/projects/checkout/environments/4", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if environments.delete != (domain.DeleteEnvironmentCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4}) {
		t.Fatalf("command = %+v", environments.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestEnvironments_Error(t *testing.T) {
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
		{"create missing name", http.MethodPost, "/projects/checkout/environments", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"create key taken", http.MethodPost, "/projects/checkout/environments", `{"name": "Production"}`, domain.ErrEnvironmentKeyTaken, http.StatusConflict, domain.ErrEnvironmentKeyTaken.Error(), true},
		{"update without version", http.MethodPut, "/projects/checkout/environments/4", `{"name": "Live"}`, nil, http.StatusBadRequest, "version and name are required", false},
		{"update without name", http.MethodPut, "/projects/checkout/environments/4", `{"version": 1}`, nil, http.StatusBadRequest, "version and name are required", false},
		{"update missing", http.MethodPut, "/projects/checkout/environments/4", `{"version": 1, "name": "Live"}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update stale", http.MethodPut, "/projects/checkout/environments/4", `{"version": 1, "name": "Live"}`, domain.ErrEnvironmentChanged, http.StatusConflict, domain.ErrEnvironmentChanged.Error(), true},
		{"delete missing", http.MethodDelete, "/projects/checkout/environments/4", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			environments := &stubEnvironments{err: tt.err}
			status, _, res := serveEnvironments[any](t, environments, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if environments.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", environments.called, tt.wantCalled)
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

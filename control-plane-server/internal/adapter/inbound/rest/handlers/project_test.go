package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubProjects struct {
	err      error
	called   bool
	projects []domain.Project
	create   domain.CreateProjectCommand
	list     domain.ListProjectsQuery
	get      domain.GetProjectQuery
	update   domain.UpdateProjectCommand
	delete   domain.DeleteProjectCommand
}

func (s *stubProjects) CreateProject(_ context.Context, command domain.CreateProjectCommand) (domain.Project, error) {
	s.called, s.create = true, command
	return s.project(5, command.Name, command.Description)
}

func (s *stubProjects) ListProjects(_ context.Context, query domain.ListProjectsQuery) ([]domain.Project, error) {
	s.called, s.list = true, query
	return s.projects, s.err
}

func (s *stubProjects) GetProject(_ context.Context, query domain.GetProjectQuery) (domain.Project, error) {
	s.called, s.get = true, query
	return s.project(query.ProjectId, "Checkout", nil)
}

func (s *stubProjects) UpdateProject(_ context.Context, command domain.UpdateProjectCommand) (domain.Project, error) {
	s.called, s.update = true, command
	return s.project(command.ProjectId, command.Name, command.Description)
}

func (s *stubProjects) DeleteProject(_ context.Context, command domain.DeleteProjectCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubProjects) project(id uint64, name string, description *string) (domain.Project, error) {
	if s.err != nil {
		return domain.Project{}, s.err
	}
	return domain.Project{Id: id, Name: name, Description: description, CreatedBy: 1, CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func serveProjects[T any](t *testing.T, projects *stubProjects, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewProjectHandler(projects)
	e := echo.New()
	e.POST("/projects", h.Create, signedIn)
	e.GET("/projects", h.List, signedIn)
	e.GET("/projects/:projectId", h.Get, signedIn)
	e.PUT("/projects/:projectId", h.Update, signedIn)
	e.DELETE("/projects/:projectId", h.Delete, signedIn)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodPost, "/projects", `{"name": "Checkout", "description": "Payments"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	if projects.create.UserId != 1 || projects.create.Name != "Checkout" || *projects.create.Description != "Payments" {
		t.Fatalf("command = %+v", projects.create)
	}
	if res.Data["id"] != float64(5) || res.Data["name"] != "Checkout" || res.Data["description"] != "Payments" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestListProjects(t *testing.T) {
	projects := &stubProjects{projects: []domain.Project{{Id: 1, Name: "Checkout"}, {Id: 2, Name: "Search"}}}
	status, _, res := serveProjects[[]map[string]any](t, projects, http.MethodGet, "/projects", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.list != (domain.ListProjectsQuery{UserId: 1}) {
		t.Fatalf("query = %+v", projects.list)
	}
	if len(res.Data) != 2 || res.Data[0]["name"] != "Checkout" || res.Data[1]["name"] != "Search" {
		t.Fatalf("data = %v", res.Data)
	}

	_, body, _ := serveProjects[[]map[string]any](t, &stubProjects{}, http.MethodGet, "/projects", "")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestGetProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodGet, "/projects/5", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.get != (domain.GetProjectQuery{ProjectId: 5}) || res.Data["id"] != float64(5) {
		t.Fatalf("query = %+v, data = %v", projects.get, res.Data)
	}
}

func TestUpdateProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodPut, "/projects/5", `{"name": "Billing"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdateProjectCommand{UserId: 1, ProjectId: 5, Name: "Billing"}
	if projects.update != want {
		t.Fatalf("command = %+v, want %+v", projects.update, want)
	}
	if res.Data["name"] != "Billing" || res.Data["description"] != nil {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestDeleteProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodDelete, "/projects/5", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.delete != (domain.DeleteProjectCommand{UserId: 1, ProjectId: 5}) {
		t.Fatalf("command = %+v", projects.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestProjects_Error(t *testing.T) {
	forbidden := fmt.Errorf("%w: %s", domain.ErrForbidden, domain.ProjectUpdate)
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
		{"create malformed json", http.MethodPost, "/projects", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/projects", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"create invalid name", http.MethodPost, "/projects", `{"name": " "}`, fmt.Errorf("%w: name is required", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: name is required", true},
		{"list unexpected error", http.MethodGet, "/projects", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"get invalid id", http.MethodGet, "/projects/abc", "", nil, http.StatusBadRequest, "invalid projectId", false},
		{"get zero id", http.MethodGet, "/projects/0", "", nil, http.StatusBadRequest, "invalid projectId", false},
		{"get missing", http.MethodGet, "/projects/5", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update forbidden", http.MethodPut, "/projects/5", `{"name": "Billing"}`, forbidden, http.StatusForbidden, forbidden.Error(), true},
		{"update missing name", http.MethodPut, "/projects/5", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"delete missing", http.MethodDelete, "/projects/5", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projects := &stubProjects{err: tt.err}
			status, _, res := serveProjects[any](t, projects, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if projects.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", projects.called, tt.wantCalled)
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

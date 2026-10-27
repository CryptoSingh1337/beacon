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
	listIn   domain.ListOrganizationProjectsQuery
	update   domain.UpdateProjectCommand
	delete   domain.DeleteProjectCommand
}

func (s *stubProjects) CreateProject(_ context.Context, command domain.CreateProjectCommand) (domain.Project, error) {
	s.called, s.create = true, command
	return s.project(5, command.Name, command.Description)
}

func (s *stubProjects) ListProjects(_ context.Context, query domain.ListProjectsQuery) (domain.Page[domain.Project], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Project]{Items: s.projects}, s.err
}

func (s *stubProjects) ListOrganizationProjects(_ context.Context, query domain.ListOrganizationProjectsQuery) (domain.Page[domain.Project], error) {
	s.called, s.listIn = true, query
	return domain.Page[domain.Project]{Items: s.projects}, s.err
}

func (s *stubProjects) GetProject(_ context.Context, _ domain.GetProjectQuery) (domain.Project, error) {
	s.called = true
	return domain.Project{}, s.err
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
	return domain.Project{Id: id, Key: "checkout", Name: name, Description: description, OrganizationId: 4, CreatedBy: 1, CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func serveProjects[T any](t *testing.T, projects *stubProjects, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewProjectHandler(projects)
	e := echo.New()
	e.POST("/organizations/:orgKey/projects", h.Create, signedIn, inOrganization)
	e.GET("/organizations/:orgKey/projects", h.ListInOrganization, signedIn, inOrganization)
	e.GET("/projects", h.List, signedIn)
	e.GET("/projects/:projectKey", h.Get, signedIn, inProject)
	e.PUT("/projects/:projectKey", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey", h.Delete, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodPost, "/organizations/acme/projects", `{"name": "Checkout", "description": "Payments"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	if projects.create.UserId != 1 || projects.create.OrganizationId != 4 || projects.create.Name != "Checkout" || *projects.create.Description != "Payments" {
		t.Fatalf("command = %+v", projects.create)
	}
	if res.Data["id"] != float64(5) || res.Data["key"] != "checkout" || res.Data["name"] != "Checkout" || res.Data["description"] != "Payments" || res.Data["organization_id"] != float64(4) {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestListProjects(t *testing.T) {
	projects := &stubProjects{projects: []domain.Project{{Id: 1, Name: "Checkout"}, {Id: 2, Name: "Search"}}}
	status, _, res := serveProjects[page](t, projects, http.MethodGet, "/projects", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.list != (domain.ListProjectsQuery{UserId: 1, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", projects.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["name"] != "Checkout" || res.Data.Items[1]["name"] != "Search" {
		t.Fatalf("data = %v", res.Data)
	}

	_, body, _ := serveProjects[page](t, &stubProjects{}, http.MethodGet, "/projects", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestListOrganizationProjects(t *testing.T) {
	projects := &stubProjects{projects: []domain.Project{{Id: 1, Name: "Checkout", OrganizationId: 4}}}
	status, _, res := serveProjects[page](t, projects, http.MethodGet, "/organizations/acme/projects", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.listIn != (domain.ListOrganizationProjectsQuery{UserId: 1, OrganizationId: 4, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", projects.listIn)
	}
	if len(res.Data.Items) != 1 || res.Data.Items[0]["name"] != "Checkout" || res.Data.Items[0]["organization_id"] != float64(4) {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestGetProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodGet, "/projects/checkout", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if projects.called || res.Data["id"] != float64(5) || res.Data["key"] != "checkout" || res.Data["name"] != "Checkout" {
		t.Fatalf("service called = %v, data = %v, want the project the guard loaded", projects.called, res.Data)
	}
}

func TestUpdateProject(t *testing.T) {
	projects := &stubProjects{}
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodPut, "/projects/checkout", `{"name": "Billing"}`)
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
	status, _, res := serveProjects[map[string]any](t, projects, http.MethodDelete, "/projects/checkout", "")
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
		{"create malformed json", http.MethodPost, "/organizations/acme/projects", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/organizations/acme/projects", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"create invalid name", http.MethodPost, "/organizations/acme/projects", `{"name": " "}`, fmt.Errorf("%w: name is required", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: name is required", true},
		{"list unexpected error", http.MethodGet, "/projects", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"update forbidden", http.MethodPut, "/projects/checkout", `{"name": "Billing"}`, forbidden, http.StatusForbidden, forbidden.Error(), true},
		{"update missing name", http.MethodPut, "/projects/checkout", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"delete missing", http.MethodDelete, "/projects/checkout", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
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
